package document

import (
	"fmt"

	"github.com/Deln0r/ygo"

	"grindstone/internal/biz"
)

// Recover implements biz.PageContents.Recover.
func Recover(r biz.PageReplacement, late biz.PageUpdate, earlier func() ([]biz.PageUpdate, error)) (recovered biz.PageRecovery, err error) {
	defer func() {
		if cause := recover(); cause != nil {
			recovered, err = biz.PageRecovery{}, fmt.Errorf("%w: panic: %v", biz.ErrMalformedUpdate, cause)
		}
	}()
	brought, err := ygo.ParseUpdateMeta(late.Body)
	if err != nil {
		return biz.PageRecovery{}, fmt.Errorf("%w: %v", biz.ErrMalformedUpdate, err)
	}
	// The same document without the replacement and with it.
	without, with := &document{doc: ygo.NewDoc()}, &document{doc: ygo.NewDoc()}
	for _, load := range []func() error{
		func() error { return without.Load(r.Before) },
		func() error { return with.Load(r.Before) },
		func() error { return with.Load(r.Change) },
	} {
		if err := load(); err != nil {
			return biz.PageRecovery{}, err
		}
	}
	// What builds on the replacement itself waits in without for good, and is on the page.
	add := func(updates ...biz.PageUpdate) error {
		for _, u := range updates {
			for _, d := range []*document{without, with} {
				if err := ygo.ApplyUpdate(d.doc, u.Body); err != nil {
					return fmt.Errorf("%w: %v", biz.ErrMalformedUpdate, err)
				}
			}
		}
		return nil
	}
	if err := add(r.Late...); err != nil {
		return biz.PageRecovery{}, err
	}
	if err := add(late); err != nil {
		return biz.PageRecovery{}, err
	}
	added := []biz.PageUpdate{late}
	if !takesAway(brought, without.doc, with.doc) {
		if !ygo.HasPending(without.doc) {
			return biz.PageRecovery{}, nil
		}
		stored, err := earlier()
		if err != nil {
			return biz.PageRecovery{}, err
		}
		needed, err := sameReplicas(stored, brought)
		if err != nil {
			return biz.PageRecovery{}, err
		}
		if err := add(needed...); err != nil {
			return biz.PageRecovery{}, err
		}
		if !takesAway(brought, without.doc, with.doc) {
			return biz.PageRecovery{}, nil
		}
		added = append(needed, late)
	}
	content, err := without.Content()
	return biz.PageRecovery{Added: added, Content: content}, err
}

// sameReplicas returns those of the updates that a replica in written wrote.
func sameReplicas(updates []biz.PageUpdate, written ygo.UpdateMeta) ([]biz.PageUpdate, error) {
	var same []biz.PageUpdate
	for _, u := range updates {
		meta, err := ygo.ParseUpdateMeta(u.Body)
		if err != nil {
			return nil, fmt.Errorf("read authors of a page update: %w", err)
		}
		for client := range meta.To {
			if _, wrote := written.To[client]; wrote {
				same = append(same, u)
				break
			}
		}
	}
	return same, nil
}

// span is a range of what one replica wrote, without its end.
type span struct{ start, end uint64 }

// deleted returns what of the replica s does not show any more, in order.
func deleted(s ygo.Snapshot, client uint64) []span {
	var spans []span
	for _, r := range s.DS.ClientRanges(client) {
		spans = append(spans, span{r.Start, r.End()})
	}
	return spans
}

// buried reports whether d does not show a part of what written names. That is so when its place is gone, and
// for what the update deleted itself.
func buried(d *ygo.Doc, written ygo.UpdateMeta) bool {
	state := ygo.CreateSnapshot(d)
	for client, start := range written.From {
		for _, gone := range deleted(state, client) {
			if max(start, gone.start) < min(written.To[client], gone.end) {
				return true
			}
		}
	}
	return false
}

// takesAway reports whether without shows a part of what written names that with has deleted.
func takesAway(written ygo.UpdateMeta, without, with *ygo.Doc) bool {
	shown, hidden := ygo.CreateSnapshot(without), ygo.CreateSnapshot(with)
	for client, start := range written.From {
		end := min(written.To[client], shown.SV[client])
		for _, gone := range deleted(hidden, client) {
			if !covered(span{max(start, gone.start), min(end, gone.end)}, deleted(shown, client)) {
				return true
			}
		}
	}
	return false
}

// covered reports whether the spans in by, which are in order, hold the whole of s.
func covered(s span, by []span) bool {
	for _, b := range by {
		if b.start <= s.start {
			s.start = max(s.start, b.end)
		}
	}
	return s.start >= s.end
}
