//go:build !resourcefixture

package main

import (
	"github.com/go-kratos/kratos/v3/transport"

	"grindstone/internal/biz"
	"grindstone/internal/data"
)

// workspaceCatalog returns the catalog of the product. Builds with the tag
// resourcefixture can grant all of it, see resource_fixture.go.
func workspaceCatalog() biz.WorkspaceCatalog { return biz.NewWorkspaceCatalog() }

// resourceKinds returns the kinds of resources that a preview explains besides
// scopes. The API of the product offers no other.
func resourceKinds(*data.Store) map[biz.ResourceKind]biz.FindResource { return nil }

// registerResourceFixture does nothing. Only a build with the tag resourcefixture
// has operations on fixture items.
func registerResourceFixture([]transport.Server, *data.Store, *biz.Outbox, biz.PageContents) {}

// resourceFixtureHandlers returns no handlers. Only a build with the tag
// resourcefixture changes fixture items in the background.
func resourceFixtureHandlers(*data.Store, *biz.Outbox) map[string]biz.OutboxHandler { return nil }
