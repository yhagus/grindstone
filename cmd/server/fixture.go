//go:build eventfixture

package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"grindstone/internal/biz"
	"grindstone/internal/data"
)

// This file gives tests/queue an event that is not mail. Every new account
// records one in its transaction, and the consumer creates a role named
// joined-<user ID>-<attempt>, which GET /api/v1/roles shows. A second effect of
// the same event would show up as a second role.
//
// EVENT_FIXTURE makes the consumer misbehave: "fail" returns an error without an
// effect, and "hold" keeps running after the effect until it is interrupted.

const accountCreated = "fixture_account_created"

type fixtureAccounts struct {
	biz.AccountRepo
	outbox *biz.Outbox
}

func accountRepo(store *data.Store, outbox *biz.Outbox) biz.AccountRepo {
	return fixtureAccounts{store, outbox}
}

func (r fixtureAccounts) WithAccountTransaction(ctx context.Context, fn func(biz.AccountWriter) error) error {
	return r.AccountRepo.WithAccountTransaction(ctx, func(w biz.AccountWriter) error {
		return fn(fixtureAccountWriter{w, r.outbox})
	})
}

type fixtureAccountWriter struct {
	biz.AccountWriter
	outbox *biz.Outbox
}

func (w fixtureAccountWriter) InsertUser(ctx context.Context, u biz.User, role string) error {
	if err := w.AccountWriter.InsertUser(ctx, u, role); err != nil {
		return err
	}
	_, err := w.outbox.Record(ctx, w.AccountWriter, biz.OutboxMessage{Kind: accountCreated, Payload: []byte(u.ID)})
	return err
}

func fixtureHandlers(store *data.Store) map[string]biz.OutboxHandler {
	return map[string]biz.OutboxHandler{accountCreated: func(ctx context.Context, e biz.OutboxEvent) error {
		mode := os.Getenv("EVENT_FIXTURE")
		if mode == "fail" {
			return errors.New("refused by EVENT_FIXTURE")
		}
		// The primary key admits the event once, whatever name an attempt uses.
		role := biz.Role{ID: e.ID, Name: fmt.Sprintf("joined-%s-%d", e.Payload, e.Attempt)}
		err := store.WithRoleTransaction(ctx, func(w biz.RoleWriter) error { return w.InsertRole(ctx, role) })
		if err != nil && !errors.Is(err, biz.RoleNameTaken) {
			return err
		}
		if mode == "hold" {
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	}}
}
