// Package queue_test replaces the containers of an installation while work is
// pending, and requires that it still finishes once.
package queue_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// TestQueue runs its groups in turn on one installation, because they stop its
// containers.
func TestQueue(t *testing.T) {
	in := install(t)
	t.Run("production image", func(t *testing.T) { testMail(t, in) })
	t.Run("redis", func(t *testing.T) { testRedis(t, in) })
	t.Run("trash", func(t *testing.T) { testTrash(t, in) })
	t.Run("notifications", func(t *testing.T) { testNotifications(t, in) })
	t.Run("test event", func(t *testing.T) { testEvent(t, in) })
	t.Run("redis password", func(t *testing.T) { testRedisPassword(t, in) })
}

func testMail(t *testing.T, in *installation) {
	t.Run("mail waits for the queue and survives replacing both processes", func(t *testing.T) {
		compose(t, "stop", "mailpit")
		replace(t, []string{"api"})
		support.OpenRegistration(t, "http://"+address(t, "api", "8000"), "admin@acme.internal", "test-admin-secret")
		ada := in.register(t)
		time.Sleep(2500 * time.Millisecond) // More than two dispatch rounds.
		if e := in.event(t, ada.Event); e.State != "pending" || e.Attempts != 0 {
			t.Fatalf("the API alone left the event %s after %d attempts, want it pending", e.State, e.Attempts)
		}
		if keys, err := openRedis(t, "").Keys(t.Context(), "asynq:*").Result(); err != nil || len(keys) != 0 {
			t.Fatalf("the API alone wrote queue keys %v, error %v", keys, err)
		}

		// The first worker takes the event, but no mail server answers.
		replace(t, []string{"worker"})
		in.wait(t, ada.Event, "pending", 1)
		replace(t, []string{"api", "worker"})
		compose(t, "start", "mailpit")
		in.state.MakeOutboxDue(t, ada.Event)
		in.wait(t, ada.Event, "delivered", 2)
		mails := mailTo(t, ada.Email)
		if len(mails) != 1 || !strings.Contains(mails[0], "/verify-email?token=") {
			t.Errorf("captured mail = %q, want one verification link", mails)
		}
		if names := joined(t, ""); len(names) != 0 {
			t.Errorf("the production image handled the test event: %v", names)
		}
	})

	t.Run("stopping worker finishes the delivery it runs", func(t *testing.T) {
		compose(t, "pause", "mailpit")
		ada := in.register(t)
		in.wait(t, ada.Event, "processing", 1)
		var admin struct{ AccessToken string }
		post(t, "login", adminLogin, 200, &admin)
		var jobs struct {
			Counts map[string]int
			Items  []struct {
				ID        string
				CanCancel bool
			}
		}
		request(t, "GET", "jobs?state=processing", "", admin.AccessToken, 200, &jobs)
		if jobs.Counts["processing"] != 1 || len(jobs.Items) != 1 || jobs.Items[0].ID != ada.Event || jobs.Items[0].CanCancel {
			t.Fatalf("claimed jobs = %+v", jobs)
		}
		worker := compose(t, "ps", "--quiet", "worker")
		stop := exec.CommandContext(t.Context(), "docker", "compose", "stop", "worker")
		if err := stop.Start(); err != nil {
			t.Fatal(err)
		}
		// The mail server answers only once the worker was told to stop.
		support.Poll(t, deliveryLimit, "SIGTERM to the worker", func() bool {
			return docker(t, "events", "--since", "1m", "--until", "0s", "--filter", "container="+worker, "--filter", "event=kill") != ""
		})
		// Completion has an effect but cannot yet commit. An Administrator
		// with a stale list must see a conflict even during that window.
		release := in.state.HoldRowNow(t, "outbox_events", ada.Event)
		compose(t, "unpause", "mailpit")
		in.state.AwaitBlocked(t, 1)
		request(t, "POST", "jobs/"+ada.Event, `{"action":"cancel"}`, admin.AccessToken, 409, nil)
		release()
		request(t, "POST", "jobs/"+ada.Event, `{"action":"cancel"}`, admin.AccessToken, 409, nil)
		if err := stop.Wait(); err != nil {
			t.Fatal(err)
		}
		stopWorker(t) // Checks the exit code.
		in.wait(t, ada.Event, "delivered", 1)
		if mails := mailTo(t, ada.Email); len(mails) != 1 {
			t.Errorf("captured %d mails, want 1", len(mails))
		}
	})
}

// queueWithoutWorker returns an account whose mail is a task in Redis, with no
// worker left to run it. The outbox would hand it off again only after five
// minutes, longer than any wait of this suite.
func queueWithoutWorker(t *testing.T, in *installation) account {
	t.Helper()
	replace(t, []string{"worker"}, "WORKER_CONCURRENCY=1")
	compose(t, "pause", "mailpit")
	blocker := in.register(t)
	in.wait(t, blocker.Event, "processing", 1)
	ada := in.register(t)
	in.wait(t, ada.Event, "queued", 0)
	compose(t, "kill", "worker")
	compose(t, "unpause", "mailpit")
	return ada
}

func testRedis(t *testing.T, in *installation) {
	replace(t, []string{"api"})
	t.Run("queued task survives replacing Redis", func(t *testing.T) {
		ada := queueWithoutWorker(t, in)
		// A kill leaves no time to save, and rm also removes anonymous volumes.
		compose(t, "kill", "redis")
		compose(t, "rm", "--force", "--volumes", "redis")
		replace(t, []string{"redis"})
		waitReady(t)
		replace(t, []string{"worker"})
		in.wait(t, ada.Event, "delivered", 1)
	})

	t.Run("queued task survives a full cache", func(t *testing.T) {
		ada := queueWithoutWorker(t, in)
		client := openRedis(t, "")
		value := strings.Repeat("x", 1<<20)
		for i := range 400 { // MiB, more than the limit in dependencies.yaml.
			if err := client.Set(t.Context(), "cache:"+strings.Repeat("k", i+1), value, time.Hour).Err(); err != nil {
				t.Fatalf("Redis refused cache entry %d: %v", i, err)
			}
		}
		stats, err := client.InfoMap(t.Context(), "stats").Result()
		if err != nil {
			t.Fatal(err)
		}
		if evicted := stats["Stats"]["evicted_keys"]; evicted == "0" || evicted == "" {
			t.Fatalf("Redis evicted %q keys, so the cache never filled it", evicted)
		}
		replace(t, []string{"worker"})
		in.wait(t, ada.Event, "delivered", 1)
	})

	t.Run("REDIS_DATA chooses the location", func(t *testing.T) {
		for _, tt := range []struct{ setting, kind, source string }{
			{"", "volume", "redis-data"},
			{"/srv/grindstone/redis", "bind", "/srv/grindstone/redis"},
		} {
			cmd := exec.CommandContext(t.Context(), "docker", "compose", "config", "--format", "json", "redis")
			cmd.Env = append(cmd.Environ(), "COMPOSE_FILE=compose.yaml", "COMPOSE_DISABLE_ENV_FILE=1", "REDIS_DATA="+tt.setting)
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			var project struct {
				Services map[string]struct {
					Volumes []struct{ Type, Source, Target string }
				}
			}
			if err := json.Unmarshal(out, &project); err != nil {
				t.Fatal(err)
			}
			volumes := project.Services["redis"].Volumes
			if len(volumes) != 1 || volumes[0].Type != tt.kind || volumes[0].Source != tt.source || volumes[0].Target != "/data" {
				t.Errorf("REDIS_DATA=%q mounts %+v, want %s %s at /data", tt.setting, volumes, tt.kind, tt.source)
			}
		}
	})
}

// testTrash loses the tasks of the cleanup together with the worker that ran one.
// Only PostgreSQL knows then what has to be purged.
func testTrash(t *testing.T, in *installation) {
	compose(t, "stop", "worker")
	replace(t, []string{"api"}, "EMAIL_VERIFICATION_ENABLED=false")
	ada := in.register(t)
	var admin, session struct{ AccessToken string }
	post(t, "login", adminLogin, 200, &admin)
	post(t, "login", `{"email":"`+ada.Email+`","password":"correct-horse"}`, 200, &session)
	create := func(token, path, body string) string {
		t.Helper()
		var created struct{ ID string }
		request(t, "POST", path, body, token, 201, &created)
		return created.ID
	}
	workspaceID := create(admin.AccessToken, "workspaces", `{"name":"Cleaning","slug":"cleaning","ownerEmail":"`+ada.Email+`"}`)
	workspace := "workspaces/" + workspaceID
	project := create(session.AccessToken, workspace+"/projects", `{"name":"Atlas","identifier":"ATL"}`)
	trash := func() []string {
		t.Helper()
		var page struct{ Items []struct{ ID, Name string } }
		request(t, "GET", workspace+"/trash", "", session.AccessToken, 200, &page)
		var found []string
		for _, i := range page.Items {
			found = append(found, i.Name+" "+i.ID)
		}
		return found
	}
	deletion := func(name string) string {
		t.Helper()
		list := create(session.AccessToken, workspace+"/projects/"+project+"/lists", `{"name":"`+name+`"}`)
		request(t, "DELETE", workspace+"/lists/"+list, "", session.AccessToken, 204, nil)
		_, id, _ := strings.Cut(trash()[0], " ")
		return id
	}
	kept, expired := deletion("Kept"), deletion("Expired")
	in.state.BackdateDeletion(t, expired, 31*24*time.Hour)

	release := in.state.HoldRowNow(t, "workspaces", workspaceID)
	cleaning := []string{"TRASH_CLEANUP_INTERVAL=1s", "WORKER_CONCURRENCY=1"}
	replace(t, []string{"worker"}, cleaning...)
	in.state.AwaitBlocked(t, 1)
	client := openRedis(t, "")
	support.Poll(t, deliveryLimit, "a second task", func() bool {
		waiting, err := client.LLen(t.Context(), "asynq:{default}:pending").Result()
		return err == nil && waiting > 0
	})
	compose(t, "kill", "worker")
	if err := client.FlushAll(t.Context()).Err(); err != nil {
		t.Fatal(err)
	}
	release()
	if got, want := trash(), []string{"Kept " + kept, "Expired " + expired}; !slices.Equal(got, want) {
		t.Fatalf("the Trash holds %q, want %q", got, want)
	}

	replace(t, []string{"worker"}, cleaning...)
	support.Poll(t, deliveryLimit, "the purge", func() bool { return slices.Equal(trash(), []string{"Kept " + kept}) })
}

// testNotifications kills the worker after it stored a notification and before it could say so.
func testNotifications(t *testing.T, in *installation) {
	compose(t, "stop", "worker")
	replace(t, []string{"api"}, "EMAIL_VERIFICATION_ENABLED=false")
	owner, colleague := in.register(t), in.register(t)
	var admin, mine, theirs struct{ AccessToken string }
	post(t, "login", adminLogin, 200, &admin)
	post(t, "login", `{"email":"`+owner.Email+`","password":"correct-horse"}`, 200, &mine)
	post(t, "login", `{"email":"`+colleague.Email+`","password":"correct-horse"}`, 200, &theirs)
	var created struct{ ID string }
	create := func(token, path, body string) string {
		t.Helper()
		request(t, "POST", path, body, token, 201, &created)
		return created.ID
	}
	workspaceID := create(admin.AccessToken, "workspaces", `{"name":"Telling","slug":"telling","ownerEmail":"`+owner.Email+`"}`)
	workspace := "workspaces/" + workspaceID
	var categories []struct{ ID string }
	request(t, "GET", workspace+"/status-categories", "", mine.AccessToken, 200, &categories)
	workflow := create(mine.AccessToken, workspace+"/workflows", `{"name":"Delivery","statuses":[{"name":"Pending","color":"#8b8d98","categoryId":"`+categories[1].ID+`"}]}`)
	project := create(mine.AccessToken, workspace+"/projects", `{"name":"Atlas","identifier":"ATL","workflowId":"`+workflow+`"}`)
	list := create(mine.AccessToken, workspace+"/projects/"+project+"/lists", `{"name":"List"}`)
	item := create(mine.AccessToken, workspace+"/work-items", `{"listId":"`+list+`","title":"Ship"}`)
	in.state.AddMember(t, workspaceID, colleague.ID)
	var roles struct{ Items []struct{ ID, Name string } }
	request(t, "GET", workspace+"/roles", "", mine.AccessToken, 200, &roles)
	member := roles.Items[slices.IndexFunc(roles.Items, func(r struct{ ID, Name string }) bool { return r.Name == "Member" })]
	request(t, "PUT", workspace+"/scopes/"+workspaceID+"/assignments/"+colleague.ID, `{"roleIds":["`+member.ID+`"],"expectedRoleIds":[]}`, mine.AccessToken, 200, nil)
	create(theirs.AccessToken, workspace+"/work-items/"+item+"/comments", `{"body":"Ready?"}`)
	event := in.state.LatestEventOf(t, "comment.created")
	count := func() int {
		t.Helper()
		var counts struct{ Unread int }
		request(t, "GET", workspace+"/inbox/counts", "", mine.AccessToken, 200, &counts)
		return counts.Unread
	}

	// The worker waits for the inbox, and then for the event that it wants to finish.
	releaseInbox := in.state.HoldRowNow(t, "workspace_memberships", in.state.MembershipID(t, workspaceID, owner.ID))
	replace(t, []string{"worker"})
	in.state.AwaitBlocked(t, 1)
	releaseEvent := in.state.HoldRowNow(t, "outbox_events", event)
	releaseInbox()
	support.Poll(t, deliveryLimit, "the notification", func() bool { return count() == 1 })
	compose(t, "kill", "worker")
	releaseEvent()
	in.wait(t, event, "processing", 1)
	in.state.ExpireClaim(t, event)
	replace(t, []string{"worker"})
	in.wait(t, event, "delivered", 2)
	if got := count(); got != 1 {
		t.Errorf("the owner has %d notifications, want the one of the first attempt", got)
	}
}

// testEvent follows an event that is not mail. Each account records one, whose
// effect is a role named after the account.
func testEvent(t *testing.T, in *installation) {
	fixture := []string{"BACKEND_IMAGE=" + in.fixture, "EMAIL_VERIFICATION_ENABLED=false"}
	compose(t, "stop", "worker")
	replace(t, []string{"api"}, fixture...)
	support.OpenRegistration(t, "http://"+address(t, "api", "8000"), "admin@acme.internal", "test-admin-secret")
	worker := func(t *testing.T, mode string) {
		t.Helper()
		replace(t, []string{"worker"}, append(slices.Clone(fixture), "EVENT_FIXTURE="+mode)...)
	}
	waitEffect := func(t *testing.T, a account) {
		t.Helper()
		support.Poll(t, deliveryLimit, "effect of the event", func() bool { return len(joined(t, a.ID)) > 0 })
	}
	requireOneEffect := func(t *testing.T, a account) {
		t.Helper()
		if names := joined(t, a.ID); !slices.Equal(names, []string{"joined-" + a.ID + "-1"}) {
			t.Errorf("effects = %v, want only that of the first attempt", names)
		}
	}

	t.Run("rolled back operation has no effect", func(t *testing.T) {
		before := in.register(t)
		repair := in.state.BreakProfiles(t)
		post(t, "register", `{"email":"grace@example.test","password":"correct-horse","name":"Grace"}`, 500, nil)
		repair()
		if latest := in.state.LatestOutboxEvent(t); latest != before.Event {
			t.Errorf("the failed registration left event %s", latest)
		}
		// The queue is first in, first out: the later event comes after any other.
		after := in.register(t)
		worker(t, "")
		in.wait(t, after.Event, "delivered", 1)
		requireOneEffect(t, before)
		requireOneEffect(t, after)
		if names := joined(t, ""); len(names) != 2 {
			t.Errorf("effects = %v, want those of the two committed accounts", names)
		}
	})

	t.Run("event of a worker killed after the effect has one effect", func(t *testing.T) {
		worker(t, "hold")
		ada := in.register(t)
		waitEffect(t, ada)
		compose(t, "kill", "worker")
		in.state.ExpireClaim(t, ada.Event)
		worker(t, "")
		in.wait(t, ada.Event, "delivered", 2)
		requireOneEffect(t, ada)
	})

	t.Run("event of a stopped worker is handed back and has one effect", func(t *testing.T) {
		worker(t, "hold")
		ada := in.register(t)
		waitEffect(t, ada)
		stopWorker(t)
		in.wait(t, ada.Event, "pending", 0)
		worker(t, "")
		in.wait(t, ada.Event, "delivered", 1)
		requireOneEffect(t, ada)
	})

	t.Run("Administrator cancels pending jobs without their payload", func(t *testing.T) {
		compose(t, "stop", "worker")
		ada := in.register(t)
		var admin, staff struct{ AccessToken string }
		post(t, "login", adminLogin, 200, &admin)
		post(t, "login", `{"email":"`+ada.Email+`","password":"correct-horse"}`, 200, &staff)
		request(t, "GET", "jobs", "", staff.AccessToken, 403, nil)
		var raw json.RawMessage
		request(t, "GET", "jobs", "", admin.AccessToken, 200, &raw)
		if strings.Contains(string(raw), ada.ID) || strings.Contains(string(raw), "payload") {
			t.Fatal("job diagnostics disclosed private content")
		}
		var page struct {
			Counts map[string]int
			Items  []struct {
				ID, State, CreatedAt string
				CanCancel            bool
			}
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Fatal(err)
		}
		if page.Counts["pending"] < 1 || len(page.Items) == 0 || page.Items[0].ID != ada.Event || page.Items[0].State != "pending" || !page.Items[0].CanCancel {
			t.Fatalf("pending jobs = %+v", page)
		}
		if _, err := time.Parse(time.RFC3339Nano, page.Items[0].CreatedAt); err != nil {
			t.Fatal(err)
		}
		path := "jobs/" + ada.Event
		request(t, "POST", path, `{"action":"cancel"}`, staff.AccessToken, 403, nil)
		request(t, "POST", path, `{"action":"retry"}`, admin.AccessToken, 409, nil)
		request(t, "POST", path, `{"action":"cancel"}`, admin.AccessToken, 200, nil)
		request(t, "POST", path, `{"action":"cancel"}`, admin.AccessToken, 409, nil)
		request(t, "GET", "jobs?state=cancelled", "", admin.AccessToken, 200, &page)
		if page.Counts["cancelled"] != 1 || len(page.Items) != 1 || page.Items[0].State != "cancelled" || page.Items[0].CanCancel {
			t.Fatalf("cancelled jobs = %+v", page)
		}
		worker(t, "")
		marker := in.register(t)
		in.wait(t, marker.Event, "delivered", 1)
		if names := joined(t, ada.ID); len(names) != 0 {
			t.Errorf("cancelled job had effects %v", names)
		}
		stopWorker(t)
	})

	t.Run("failing event ends as failed after five attempts", func(t *testing.T) {
		var admin struct{ AccessToken string }
		post(t, "login", adminLogin, 200, &admin)
		worker(t, "fail")
		ada := in.register(t)
		for attempt := range 4 {
			in.wait(t, ada.Event, "pending", attempt+1)
			if attempt == 0 {
				var scheduled struct {
					Counts map[string]int
					Items  []struct {
						State     string
						CanCancel bool
					}
				}
				request(t, "GET", "jobs?state=scheduled", "", admin.AccessToken, 200, &scheduled)
				if scheduled.Counts["scheduled"] < 1 || len(scheduled.Items) == 0 || scheduled.Items[0].CanCancel {
					t.Fatalf("scheduled = %+v", scheduled)
				}
			}
			in.state.MakeOutboxDue(t, ada.Event)
		}
		in.wait(t, ada.Event, "failed", 5)
		if e := in.event(t, ada.Event); e.LastError != "attempts_exhausted" {
			t.Errorf("last error = %q, want attempts_exhausted", e.LastError)
		}
		if names := joined(t, ada.ID); len(names) != 0 {
			t.Errorf("a failed event had effects %v", names)
		}
		stopWorker(t)
		path := "jobs/" + ada.Event
		var staff struct{ AccessToken string }
		post(t, "login", `{"email":"`+ada.Email+`","password":"correct-horse"}`, 200, &staff)
		request(t, "POST", path, `{"action":"retry"}`, staff.AccessToken, 403, nil)
		request(t, "POST", path, `{"action":"cancel"}`, admin.AccessToken, 409, nil)
		var page struct {
			Items []struct {
				ID, State string
				CanRetry  bool
				Attempts  []struct {
					Result, StartedAt string
					DurationMs        int
					Manual            bool
				}
			}
		}
		request(t, "GET", "jobs?state=failed", "", admin.AccessToken, 200, &page)
		if len(page.Items) == 0 || page.Items[0].ID != ada.Event || !page.Items[0].CanRetry || len(page.Items[0].Attempts) != 5 || page.Items[0].Attempts[0].Result != "send_failed" || page.Items[0].Attempts[4].Result != "attempts_exhausted" {
			t.Fatalf("failed history = %+v", page)
		}
		request(t, "POST", path, `{"action":"retry"}`, admin.AccessToken, 200, nil)
		request(t, "POST", path, `{"action":"retry"}`, admin.AccessToken, 409, nil)
		worker(t, "")
		in.wait(t, ada.Event, "delivered", 1)
		request(t, "POST", path, `{"action":"cancel"}`, admin.AccessToken, 409, nil)
		request(t, "GET", "jobs?state=completed", "", admin.AccessToken, 200, &page)
		if len(page.Items) == 0 || page.Items[0].ID != ada.Event || len(page.Items[0].Attempts) != 6 {
			t.Fatalf("completed history = %+v", page)
		}
		history := page.Items[0].Attempts
		if history[4].Result != "attempts_exhausted" || history[5].Result != "completed" || !history[5].Manual || history[5].DurationMs < 0 {
			t.Fatalf("after retry = %+v", history)
		}
		if _, err := time.Parse(time.RFC3339Nano, history[5].StartedAt); err != nil {
			t.Fatal(err)
		}
		requireOneEffect(t, ada)
	})
}

// testRedisPassword gives Redis a password, which every process then needs. It
// runs last, because the other groups use a Redis without one.
func testRedisPassword(t *testing.T, in *installation) {
	const password, wrong = "test-redis-secret", "other-redis-secret"
	requireHidden := func(t *testing.T, output string) {
		t.Helper()
		if strings.Contains(output, password) || strings.Contains(output, wrong) {
			t.Errorf("a password of Redis appears in:\n%s", output)
		}
	}
	// requireAnswer runs a command in the worker's container.
	requireAnswer := func(t *testing.T, succeeds bool, want string, command ...string) {
		t.Helper()
		got, succeeded := attempt(t, append([]string{"compose", "exec", "-T", "worker"}, command...)...)
		if succeeded != succeeds || !strings.Contains(got, want) {
			t.Errorf("%v succeeded = %t and printed %q, want %t and %q", command, succeeded, got, succeeds, want)
		}
		requireHidden(t, got)
	}
	// seed returns what the seed prints. It works without Redis, but warns that
	// nobody learns of its changes.
	const unannounced = "live changes lost at shutdown"
	seed := func(t *testing.T, given string) string {
		t.Helper()
		got, succeeded := attempt(t, "compose", "run", "--rm", "--no-deps", "--env", "REDIS_PASSWORD="+given, "--entrypoint", "/app/seed", "api")
		if !succeeded {
			t.Errorf("the seed failed:\n%s", got)
		}
		requireHidden(t, got)
		return got
	}

	compose(t, "stop", "worker")
	replace(t, []string{"redis"}, "REDIS_PASSWORD="+password)
	replace(t, []string{"api"}, "REDIS_PASSWORD="+password) // Ready only once Redis answers it.
	ada := in.register(t)

	for _, tt := range []struct{ name, given, refusal string }{
		{"wrong password", wrong, "WRONGPASS"},
		{"missing password", "", "NOAUTH"},
	} {
		t.Run(tt.name+" leaves the mail waiting", func(t *testing.T) {
			replace(t, []string{"worker"}, "REDIS_PASSWORD="+tt.given)
			var log string
			support.Poll(t, deliveryLimit, "a refused handoff to the queue", func() bool {
				log, _ = attempt(t, "compose", "logs", "worker")
				return strings.Contains(log, "outbox dispatch failed") && strings.Contains(log, tt.refusal)
			})
			requireHidden(t, log)
			in.wait(t, ada.Event, "pending", 0)
			requireAnswer(t, false, "queue status failed: check Redis connectivity", "/app/queue", "status")
			requireAnswer(t, false, "cannot reach Redis", "/app/healthcheck", "worker")
			if got := seed(t, tt.given); !strings.Contains(got, unannounced) || !strings.Contains(got, tt.refusal) {
				t.Errorf("the seed printed %q, want %q and %q", got, unannounced, tt.refusal)
			}
		})
	}

	t.Run("right password delivers the mail", func(t *testing.T) {
		// The worker reads this policy on a connection of its own.
		if err := openRedis(t, password).ConfigSet(t.Context(), "maxmemory-policy", "allkeys-lru").Err(); err != nil {
			t.Fatal(err)
		}
		replace(t, []string{"worker"}, "REDIS_PASSWORD="+password)
		in.wait(t, ada.Event, "delivered", 1)
		if mails := mailTo(t, ada.Email); len(mails) != 1 {
			t.Errorf("captured %d mails, want 1", len(mails))
		}
		requireAnswer(t, true, "Consumer: running", "/app/queue", "status")
		requireAnswer(t, true, "ok", "/app/healthcheck", "worker")
		if got := seed(t, password); strings.Contains(got, unannounced) {
			t.Errorf("the seed could not announce its changes:\n%s", got)
		}
		log, _ := attempt(t, "compose", "logs", "api", "worker")
		if !strings.Contains(log, "Redis can evict queued jobs") {
			t.Errorf("the worker did not read the policy of Redis:\n%s", log)
		}
		requireHidden(t, log)
	})

	t.Run("config.yaml cannot hold the password", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(file, []byte("REDIS_PASSWORD: "+password+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		container := docker(t, "create", "--entrypoint", "/app/queue", in.image, "status")
		defer docker(t, "rm", container)
		docker(t, "cp", file, container+":/app/configs/config.yaml")
		got, succeeded := attempt(t, "start", "--attach", container)
		if want := "remove REDIS_PASSWORD from configs/config.yaml and supply it via the environment"; succeeded || !strings.Contains(got, want) {
			t.Errorf("queue status succeeded = %t and printed %q, want a failure with %q", succeeded, got, want)
		}
		requireHidden(t, got)
	})
}
