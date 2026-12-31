# Rehearse the schema 64 to 65 upgrade

This exercise covers 1.0.0-rc.1 at `d4fce630a06100757fac5fe4662caa1207a01ecb`
through 1.0.0-rc.2. Keep both image pairs and their manifests. See the
[operator procedure](installation.md#upgrade) for a live installation.

Use a disposable Docker host with the [development tools](development.md),
Chromium, the pinned web dependencies, Python 3, Git history including the
source commit and PostgreSQL 18 client tools on PATH. The rehearsal rebuilds
the operator CLI from that source with its version and runs it with the
matching migrations. The API, worker and frontend use the recorded images.
From the repository root, build only missing pairs on a clean host. Each
build refuses to overwrite an existing tag or manifest.

```sh
sh scripts/upgrade-source.sh ../source.json
sh scripts/candidate.sh 1.0.0-rc.2 ../candidate.json
```

For an existing pair, use the original manifest and local images. Keep the
test output private. Record image IDs, revisions, schemas, recovery time,
elapsed restore time, object count and the result for each path.

```sh
GRINDSTONE_SOURCE="$PWD/../source.json" \
GRINDSTONE_CANDIDATE="$PWD/../candidate.json" \
go test -v -count=1 -timeout 15m ./tests/deployment -run '^TestReleaseUpgrade$'
```

## What a pass establishes

1. **Image rollback.** After draining the worker, stage the candidate containers
   without starting writers. Only migration 65 should be pending. Revert both
   images on the unchanged database and bucket. Sign in as an existing member
   in Chromium and check the role, current page, named earlier version and file.
2. **Recovery gate.** Stop the drained worker and submit one assignment before
   stopping the API. Verify the encrypted backup rejects each incorrect key
   independently. Check migration 65 is still pending. Verify with the original
   keys and restore the database and three objects into fresh isolated services.
   Keep the recovery applications stopped. A failed check stops the rehearsal.
3. **Interrupted rollout.** Apply migration 65 once and interrupt the rollout
   before seed or startup. With no evidence that rc.1 supports schema 65,
   activate the restored schema 64 copy with its original outbox key and a
   fresh JWT secret. Check the records and pending job before starting the worker.
4. **Successful rollout.** Shut down the recovery applications. Resume the
   isolated schema 65 installation with seed and startup. Both paths check
   readiness, the running image IDs, sign-in, retained data and downloaded
   bytes. After a worker restart each independent Inbox must show one assignment
   with its creation history. The original job ID must have one completed attempt.

Never activate both copies against real delivery destinations. This exercise
uses independent Inboxes and local mail. It cannot prove exactly-once delivery
to an external recipient. After any writes or external sends, reconcile them
and reapply revocations before reopening traffic. If the schema or data has
changed and compatibility is unknown, [restore the matched backup](installation.md#restore-an-encrypted-backup).
A down migration can discard records.
