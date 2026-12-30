package document

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Deln0r/ygo"
	"github.com/Deln0r/ygo/protocol"

	"grindstone/internal/biz"
)

// The messages are those of y-websocket, with the authentication and the acknowledgement of
// Hocuspocus. docs/api.md describes them for clients.

// ErrMalformed is wrapped by the error for a message without a meaning.
var ErrMalformed = errors.New("malformed message")

// MessageKind says which field of a Message holds what the client sent.
type MessageKind int

const (
	// TokenMessage carries an access token.
	TokenMessage MessageKind = iota
	// VectorMessage asks for what a document with the vector lacks.
	VectorMessage
	// AnswerMessage carries everything that the server lacks, and UpdateMessage one edit.
	AnswerMessage
	UpdateMessage
	// PresenceMessage tells about participants.
	PresenceMessage
)

// Message is one that a client sent.
type Message struct {
	Kind MessageKind
	// Token is a secret: never log it.
	Token string
	// Body is a vector or an update.
	Body         []byte
	Participants []biz.PageParticipant
}

const (
	// maxPresence is how many participants one message can name. An editor names itself.
	maxPresence = 4
	// maxPresenceState bounds the JSON of one participant.
	maxPresenceState = 4 << 10
)

// Read decodes one message of a client.
func Read(data []byte) (Message, error) {
	message, rest, err := protocol.Read(data)
	if err != nil || len(rest) > 0 {
		return Message{}, ErrMalformed
	}
	switch message.Type {
	case protocol.MessageAuth:
		auth, err := protocol.ReadHocuspocusAuth(message.Payload)
		if err != nil || auth.Type != protocol.HocuspocusToken || auth.Request {
			return Message{}, fmt.Errorf("%w: no token", ErrMalformed)
		}
		return Message{Kind: TokenMessage, Token: auth.Value}, nil
	case protocol.MessageSync:
		kinds := map[protocol.SyncType]MessageKind{protocol.SyncStep1: VectorMessage, protocol.SyncStep2: AnswerMessage, protocol.SyncUpdate: UpdateMessage}
		kind, known := kinds[message.Sync.Type]
		if !known {
			return Message{}, fmt.Errorf("%w: unknown sync message", ErrMalformed)
		}
		return Message{Kind: kind, Body: message.Sync.Payload}, nil
	case protocol.MessageAwareness:
		participants, err := readPresence(message.Payload)
		return Message{Kind: PresenceMessage, Participants: participants}, err
	default:
		return Message{}, fmt.Errorf("%w: unknown type", ErrMalformed)
	}
}

func readPresence(update []byte) ([]biz.PageParticipant, error) {
	valid := true
	next := func() uint64 {
		value, size := binary.Uvarint(update)
		if size <= 0 {
			valid = false
			return 0
		}
		update = update[size:]
		return value
	}
	count := next()
	if count > maxPresence {
		return nil, fmt.Errorf("%w: too many participants", ErrMalformed)
	}
	var participants []biz.PageParticipant
	for range count {
		p := biz.PageParticipant{ClientID: next(), Clock: next()}
		size := next()
		if !valid || p.ClientID > ygo.MaxClientID || size > maxPresenceState || size > uint64(len(update)) || !json.Valid(update[:size]) {
			return nil, fmt.Errorf("%w: participant", ErrMalformed)
		}
		p.State, update = update[:size:size], update[size:]
		participants = append(participants, p)
	}
	if !valid || len(update) > 0 {
		return nil, fmt.Errorf("%w: participants", ErrMalformed)
	}
	return participants, nil
}

// EncodeAccess tells the client whether it may edit the page.
func EncodeAccess(editable bool) []byte {
	if editable {
		return protocol.EncodeHocuspocusAuthenticated("read-write")
	}
	return protocol.EncodeHocuspocusAuthenticated("readonly")
}

// EncodeRequest asks for everything that a document with the vector lacks.
func EncodeRequest(vector []byte) []byte {
	return protocol.EncodeSyncMessage(protocol.EncodeSyncStep1(vector))
}

// EncodeAnswer answers a VectorMessage.
func EncodeAnswer(update []byte) []byte {
	return protocol.EncodeSyncMessage(protocol.EncodeSyncStep2(update))
}

// EncodeUpdate hands on an edit of somebody else.
func EncodeUpdate(update []byte) []byte {
	return protocol.EncodeSyncMessage(protocol.EncodeUpdate(update))
}

// EncodeStored says that an edit is stored.
func EncodeStored() []byte { return protocol.EncodeSyncStatus(true) }

// EncodeRefused says that an edit is not stored, and why. Hocuspocus has no reason there, and its clients
// ignore what follows.
func EncodeRefused(why biz.PageRefusal) []byte {
	return appendString(protocol.EncodeSyncStatus(false), string(why))
}

// EncodeParticipants tells who came, moved or left.
func EncodeParticipants(participants []biz.PageParticipant) []byte {
	update := binary.AppendUvarint(nil, uint64(len(participants)))
	for _, p := range participants {
		update = binary.AppendUvarint(update, p.ClientID)
		update = binary.AppendUvarint(update, p.Clock)
		state := string(p.State)
		if state == "" {
			state = "null"
		}
		update = appendString(update, state)
	}
	return protocol.EncodeAwareness(update)
}

// appendString adds the text in UTF-8 after its length.
func appendString(message []byte, text string) []byte {
	return append(binary.AppendUvarint(message, uint64(len(text))), text...)
}
