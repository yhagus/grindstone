//go:build resourcefixture

package main

import (
	"github.com/go-kratos/kratos/v3/transport"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"gorm.io/gorm"

	"grindstone/cmd/server/internal/resourcefixture"
	"grindstone/internal/biz"
	"grindstone/internal/data"
)

// This file gives tests/migration work items before the product has them. The
// operations are in the package resourcefixture. They pass the same
// authentication, access policy and validation as every other operation.

// workspaceCatalog makes the whole catalog available, so that tests can grant
// permissions through the operations on roles.
func workspaceCatalog() biz.WorkspaceCatalog {
	catalog := biz.NewWorkspaceCatalog()
	for i := range catalog {
		catalog[i].Available = true
	}
	return catalog
}

func resourceKinds(store *data.Store) map[biz.ResourceKind]biz.FindResource {
	return map[biz.ResourceKind]biz.FindResource{biz.WorkItemResource: resourcefixture.Items{Store: store}.Find}
}

func workItems() func(tx *gorm.DB) biz.WorkItems {
	return func(tx *gorm.DB) biz.WorkItems { return resourcefixture.Statuses{Tx: tx} }
}

func resourceFixtureHandlers(store *data.Store, outbox *biz.Outbox) map[string]biz.OutboxHandler {
	return (&resourcefixture.Service{Store: store, Outbox: outbox}).Handlers()
}

func registerResourceFixture(transports []transport.Server, store *data.Store, outbox *biz.Outbox) {
	for _, t := range transports {
		if srv, ok := t.(*khttp.Server); ok {
			resourcefixture.RegisterFixtureServiceHTTPServer(srv, &resourcefixture.Service{Store: store, Outbox: outbox})
		}
	}
}
