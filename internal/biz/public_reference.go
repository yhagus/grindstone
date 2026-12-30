package biz

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
)

// referenceKind is what a sealed text of PublicReferences stands for.
type referenceKind string

const (
	groupReference  referenceKind = "group"
	cursorReference referenceKind = "cursor"
)

// PublicReferences encrypts what readers without an account name in another request, so that it tells them nothing. A
// text means something for the same publication and kind alone.
type PublicReferences struct {
	aead cipher.AEAD
	// nonces is the key of the nonces.
	nonces []byte
}

// NewPublicReferences derives keys of its own from key, which is one of the installation. Another key makes every
// earlier text unreadable.
func NewPublicReferences(key []byte) (*PublicReferences, error) {
	derive := func(purpose string) ([]byte, error) { return hkdf.Key(sha256.New, key, nil, purpose, 32) }
	sealing, err := derive("grindstone public references: encryption")
	if err != nil {
		return nil, err
	}
	nonces, err := derive("grindstone public references: nonces")
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(sealing)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	return &PublicReferences{aead: aead, nonces: nonces}, err
}

// binding returns the additional data for a text of the publication.
func (kind referenceKind) binding(publicationID string) []byte {
	return []byte(string(kind) + " " + publicationID)
}

// seal returns text for the readers of the publication. The nonce comes from everything that is encrypted, so equal texts
// stay equal and clients can compare them.
func (p *PublicReferences) seal(publicationID string, kind referenceKind, text string) string {
	binding := kind.binding(publicationID)
	mac := hmac.New(sha256.New, p.nonces)
	mac.Write(binary.BigEndian.AppendUint64(nil, uint64(len(binding))))
	mac.Write(binding)
	mac.Write([]byte(text))
	nonce := mac.Sum(nil)[:p.aead.NonceSize()]
	return base64.RawURLEncoding.EncodeToString(p.aead.Seal(nonce, nonce, []byte(text), binding))
}

// open returns what seal got, or NotFound for any text that is not from there.
func (p *PublicReferences) open(publicationID string, kind referenceKind, sealed string) (string, error) {
	data, err := base64.RawURLEncoding.Strict().DecodeString(sealed)
	n := p.aead.NonceSize()
	if err != nil || len(data) < n {
		return "", NotFound
	}
	text, err := p.aead.Open(nil, data[:n], data[n:], kind.binding(publicationID))
	if err != nil {
		return "", NotFound
	}
	return string(text), nil
}
