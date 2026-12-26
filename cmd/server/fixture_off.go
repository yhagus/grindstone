//go:build !eventfixture

package main

import (
	"grindstone/internal/biz"
	"grindstone/internal/data"
)

// accountRepo returns the store. Builds with the tag eventfixture record a test
// event with every new account, see fixture.go.
func accountRepo(store *data.Store, _ *biz.Outbox) biz.AccountRepo { return store }

// fixtureHandlers returns no handlers. Only a build with the tag eventfixture
// has test consumers.
func fixtureHandlers(*data.Store) map[string]biz.OutboxHandler {
	return map[string]biz.OutboxHandler{}
}
