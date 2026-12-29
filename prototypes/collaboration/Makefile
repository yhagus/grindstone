COMPOSE := DB_PASSWORD=prototype docker compose
SETTINGS := DATABASE_URL="postgres://prototype:prototype@127.0.0.1:55481/prototype?sslmode=disable" REDIS_ADDR=127.0.0.1:56481 DEMO=true

.PHONY: run down client test compare
# Starts PostgreSQL, Redis and the server on 127.0.0.1:8090 with the document
# "demo". ADDR=127.0.0.1:8091 make run starts a second server beside it.
run:
	$(COMPOSE) up --detach --wait
	$(SETTINGS) go run ./cmd/collaboration

# Removes the containers and their data.
down:
	$(COMPOSE) down --volumes

client:
	pnpm install --frozen-lockfile

# Needs Docker, Node.js and a C compiler for the race detector.
test: client
	go test -count=1 -timeout 20m ./tests

# Compares the Go implementations of Yjs on the same documents.
compare: client
	cd compare && go test -count=1 -v ./...
