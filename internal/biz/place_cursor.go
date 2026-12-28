package biz

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

// placeCursor is the content of a cursor that continues behind a record, which has a moment and
// an ID. The client could read and change it. It gives no access: it is only a place to continue
// from.
type placeCursor interface {
	place() (at time.Time, id string)
}

func writePlaceCursor(c placeCursor) string {
	// Nothing in it can fail to be JSON.
	document, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(document)
}

// readPlaceCursor returns what writePlaceCursor wrote, or UnknownCursor when the place is none
// that PostgreSQL can compare. The caller checks the rest of the content.
func readPlaceCursor[C placeCursor](cursor string) (C, error) {
	var c, none C
	document, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || json.Unmarshal(document, &c) != nil {
		return none, UnknownCursor
	}
	at, id := c.place()
	if _, valid := canonicalID(id); !valid || !datable(at) {
		return none, UnknownCursor
	}
	return c, nil
}
