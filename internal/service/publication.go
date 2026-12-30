package service

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

func publicationState(s biz.PublicationState) *v1.PublicationState {
	out := &v1.PublicationState{IsSharingEnabled: s.SharingEnabled, IsPublished: s.Current != nil, IsOpen: s.Open(), CanPublish: s.MayPublish, CanWithdraw: s.MayWithdraw}
	if p := s.Current; p != nil {
		out.PublishedAt, out.PublishedBy = timestamppb.New(p.PublishedAt), publicationPerson(p.PublishedBy)
		if p.Token != "" {
			out.Token = &p.Token
		}
	}
	return out
}

// publicationPerson returns nil once the account is deleted.
func publicationPerson(p biz.NamedReference) *v1.PublicationPerson {
	if p.ID == "" {
		return nil
	}
	return &v1.PublicationPerson{Id: p.ID, Name: p.Name}
}

func publicationEntries(history []biz.PublicationEntry) []*v1.PublicationEntry {
	var out []*v1.PublicationEntry
	for _, e := range history {
		out = append(out, &v1.PublicationEntry{Action: string(e.Action), At: timestamppb.New(e.At), By: publicationPerson(e.By)})
	}
	return out
}
