package migration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"grindstone/tests/support"

	"github.com/moby/moby/client"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestDatabase(t *testing.T) {
	ctx := t.Context()
	db := support.StartDatabase(t)
	for key, value := range db.Env {
		t.Setenv(key, value)
	}
	t.Setenv("APP_ENV", "test")
	t.Setenv("JWT_SECRET", "test-only-generated-project-migration-suite")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "fff80767a763047985c08028be3f4c7a488a049aee555e67d098934c15933163")
	t.Chdir("../..")
	run := func(target string) string {
		t.Helper()
		out, err := exec.CommandContext(ctx, "make", target).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v %s", target, err, out)
		}
		return string(out)
	}
	latest := support.LatestMigration(t)
	status := func(want string) {
		t.Helper()
		out := run("db-status")
		if !strings.Contains(out, want+" "+latest) {
			t.Fatal(out)
		}
	}
	redis, err := tc.Run(ctx, support.Image(t, "redis"), tc.WithExposedPorts("6379/tcp"), tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	if err != nil {
		t.Fatal(err)
	}
	tc.CleanupContainer(t, redis)
	redisAddr, err := redis.Endpoint(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REDIS_ADDR", redisAddr)
	t.Setenv("DOCS_ENABLED", "true")
	checkServer(t, db.Container, redis, false)
	status("pending")
	run("db-migrate")
	run("db-migrate")
	status("applied")
	run("db-rollback")
	status("pending")
	run("db-migrate")
	status("applied")

	t.Setenv("SEED_ADMIN_EMAIL", " Admin@Example.Test ")
	t.Setenv("SEED_ADMIN_PASSWORD", adminPassword)
	testSeed(t, run)
	checkServer(t, db.Container, redis, true)
	t.Run("identity administration", testIdentityAdministration)
	t.Run("workspaces", testWorkspaces)
	t.Run("memberships", testMemberships)
	t.Run("ownership", testOwnership)
	t.Run("preferences", testPreferences)
	t.Run("workspace roles", testWorkspaceRoles)
	t.Run("status categories", testStatusCategories)
	t.Run("work item catalogs", testWorkItemCatalogs)
	t.Run("relationship kinds", testRelationshipKinds)
	t.Run("custom fields", testCustomFields)
	t.Run("workflows", testWorkflows)
	t.Run("transitions", testTransitions)
	t.Run("transition requirements", testTransitionRequirements)
	t.Run("workflow impact", testWorkflowImpact)
	t.Run("projects", testProjects)
	t.Run("project work items", testProjectWorkItems)
	t.Run("estimation", testEstimation)
	t.Run("cycles", testCycles)
	t.Run("closed cycles", testCycleClosures)
	t.Run("delivery analytics", testDeliveryAnalytics)
	t.Run("flow analytics", testFlowAnalytics)
	t.Run("team analytics", testTeamAnalytics)
	t.Run("saved reports", testSavedReports)
	t.Run("reporting dashboards", testReportingDashboards)
	t.Run("modules", testModules)
	t.Run("intake", testIntake)
	t.Run("intake review", testIntakeReview)
	t.Run("work items", testWorkItems)
	t.Run("personal tokens", testPersonalTokens)
	t.Run("service accounts", testServiceAccounts)
	t.Run("webhooks", testWebhooks)
	t.Run("work item edits", testWorkItemEdits)
	t.Run("edits of several work items", testWorkItemBulkEdits)
	t.Run("work item fields", testWorkItemFields)
	t.Run("submissions", testSubmissions)
	t.Run("relationships", testRelationships)
	t.Run("attachments", testAttachments)
	t.Run("attachment transfers", testAttachmentTransfers)
	t.Run("attachment cleanup", testAttachmentCleanup)
	t.Run("attachment lifecycle", testAttachmentLifecycle)
	t.Run("attachment recovery", testAttachmentRecovery)
	t.Run("comments", testComments)
	t.Run("comment assignments", testCommentAssignments)
	t.Run("time tracking", testTimeTracking)
	t.Run("inbox", testInbox)
	t.Run("reminders", testReminders)
	t.Run("notification settings", testNotificationSettings)
	t.Run("browser push", testBrowserPush)
	t.Run("my work", testMyWork)
	t.Run("pages", testPages)
	t.Run("page editing", func(t *testing.T) { testPageEditing(t, redis) })
	t.Run("page content", testPageContents)
	t.Run("page templates", testPageTemplates)
	t.Run("page versions", testPageVersions)
	t.Run("page discussions", testPageDiscussions)
	t.Run("page export", testPageExports)
	t.Run("publications", testPublications)
	t.Run("view publications", testViewPublications)
	t.Run("form publications", testFormPublications)
	t.Run("sub-items", testSubItems)
	t.Run("work item moves", testWorkItemMoves)
	t.Run("archived work items", testArchivedWorkItems)
	t.Run("deleted work items", testDeletedWorkItems)
	t.Run("work item drafts", testWorkItemDrafts)
	t.Run("work item templates", testWorkItemTemplates)
	t.Run("recurring work items", testRecurringWorkItems)
	t.Run("occurrences", testOccurrences)
	t.Run("timesheets", testTimesheets)
	t.Run("file exports", testFileExports)
	t.Run("report exports", testReportExports)
	t.Run("saved views", testSavedViews)
	t.Run("workspace search", testWorkspaceSearch)
	t.Run("automation rules", testAutomationRules)
	t.Run("automation runs", testAutomationRuns)
	t.Run("automation history", testAutomationHistory)
	t.Run("approvals", testApprovals)
	t.Run("approval enforcement", testApprovalEnforcement)
	t.Run("found work items", testFoundWorkItems)
	t.Run("queried work items", testQueriedWorkItems)
	t.Run("field activations", testFieldActivations)
	t.Run("tree", testTree)
	t.Run("sharing", testSharing)
	t.Run("trash", testTrash)
	t.Run("effective permissions", testEffectivePermissions)
	t.Run("access to resources", testResourceAccess)
	t.Run("invited roles", testInvitedRoles)
	t.Run("live updates", func(t *testing.T) { testLiveUpdates(t, redis) })
	t.Run("lock order", testLockOrder)
	t.Run("invitations", testInvitations)
	t.Run("browser and abuse controls", func(t *testing.T) { testSecurity(t, redis) })
	t.Run("HTTP contract", testContract)
}

// generousLimits are settings that keep scenarios clear of throttling.
var generousLimits = []string{"THROTTLE_LIMIT=100000", "AUTH_THROTTLE_LOGIN=100000/1m", "AUTH_THROTTLE_REGISTER=100000/1m",
	"AUTH_THROTTLE_MAIL=100000/1m", "AUTH_THROTTLE_RESET=100000/1m", "PUBLIC_THROTTLE_READ=100000/1m",
	"PUBLIC_THROTTLE_SUBMIT=100000/1m", "PUBLIC_THROTTLE_UPLOAD=100000/1m", "PUBLIC_THROTTLE_FORM=100000/1m"}

func checkServer(t *testing.T, database, redis tc.Container, seeded bool) {
	// security_test.go covers the default limits.
	addr, rpcAddr, stop := startServer(t, generousLimits...)
	// Covers every sign-in scenario and both outages. Each probe has a shorter
	// limit of its own.
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	var secrets []string
	defer func() {
		logs := stop()
		for _, secret := range secrets {
			if secret != "" && strings.Contains(logs, secret) {
				t.Error("server logged credentials")
			}
		}
	}()
	docker, err := tc.NewDockerClientWithOpts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer docker.Close()
	probe := func(t *testing.T, path string, want int) {
		t.Helper()
		deadline := time.Now().Add(8 * time.Second)
		for {
			req, err := http.NewRequestWithContext(ctx, "GET", "http://"+addr+path, nil)
			if err != nil {
				t.Fatal(err)
			}
			res, err := http.DefaultClient.Do(req)
			if err == nil {
				var body struct{ ErrorCode string }
				if want == 503 && res.StatusCode == 503 {
					err = json.NewDecoder(res.Body).Decode(&body)
				}
				res.Body.Close()
				if res.StatusCode == want && (want != 503 || body.ErrorCode == "SERVICE_UNAVAILABLE") {
					return
				}
				if want == 503 || time.Now().After(deadline) {
					t.Fatalf("%s: want %d, got %d %q %v", path, want, res.StatusCode, body.ErrorCode, err)
				}
			} else if time.Now().After(deadline) {
				t.Fatalf("%s: %v", path, err)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	probe(t, "/health", 200)
	probe(t, "/readyz", 200)
	var token, revoked string
	if seeded {
		token, secrets = testAuth(t, "http://"+addr, rpcAddr, redis)
		revoked = loggedOutToken(t, "http://"+addr)
		secrets = append(secrets, revoked)
	}
	for name, dep := range map[string]tc.Container{"database": database, "redis": redis} {
		t.Run(name+" outage", func(t *testing.T) {
			if _, err := docker.ContainerPause(ctx, dep.GetContainerID(), client.ContainerPauseOptions{}); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if _, err := docker.ContainerUnpause(ctx, dep.GetContainerID(), client.ContainerUnpauseOptions{}); err != nil {
					t.Fatal(err)
				}
			}()
			if seeded {
				authHTTP(t, "http://"+addr, "GET", "me", "", token, 503, "SERVICE_UNAVAILABLE")
				if name == "database" {
					// Redis remembers the logout, so the token stays rejected
					// while the session record is out of reach.
					authHTTP(t, "http://"+addr, "GET", "me", "", revoked, 401, "AUTH_UNAUTHENTICATED")
				}
				return
			}
			probe(t, "/health", 503)
			probe(t, "/readyz", 503)
			probe(t, "/livez", 200)
			probe(t, "/openapi.json", 200)
		})
		probe(t, "/health", 200)
		probe(t, "/readyz", 200)
	}
}

// loggedOutToken signs the administrator in and out over HTTP and returns the
// access token, which has not expired yet.
func loggedOutToken(t *testing.T, base string) string {
	t.Helper()
	b, _ := authHTTP(t, base, "POST", "login", adminLogin, "", 200, "")
	var login struct{ AccessToken string }
	if err := json.Unmarshal(b, &login); err != nil || login.AccessToken == "" {
		t.Fatalf("login returned no access token: %v", err)
	}
	authHTTP(t, base, "POST", "logout", "", login.AccessToken, 204, "")
	return login.AccessToken
}

// startServer builds and runs the server with the test environment plus env,
// waits until it is live, and stops it when the test ends. stop ends the
// process early and returns its combined output.
func startServer(t *testing.T, env ...string) (addr, rpcAddr string, stop func() string) {
	t.Helper()
	return startTaggedServer(t, "", env...)
}

// startTaggedServer is startServer for a build with the given tags.
func startTaggedServer(t *testing.T, tags string, env ...string) (addr, rpcAddr string, stop func() string) {
	t.Helper()
	addr, rpcAddr, _, stop = startProcess(t, tags, env...)
	return addr, rpcAddr, stop
}

// startProcess is startTaggedServer for a test that sends signals to the server.
func startProcess(t *testing.T, tags string, env ...string) (addr, rpcAddr string, server *os.Process, stop func() string) {
	t.Helper()
	return startRoleProcess(t, tags, nil, env...)
}

func startRoleProcess(t *testing.T, tags string, args []string, env ...string) (addr, rpcAddr string, server *os.Process, stop func() string) {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "server.exe")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-tags", tags, "-o", binary, "./cmd/server").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	addr, rpcAddr = freeAddr(t), freeAddr(t)
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, binary, args...)
	// Stopping with SIGTERM lets a coverage-instrumented server write its
	// counters; a server that ignores it is killed after the delay.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 10 * time.Second
	cmd.Env = append(os.Environ(), "HTTP_ADDR="+addr, "GRPC_ADDR="+rpcAddr)
	cmd.Env = append(cmd.Env, env...)
	var logs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logs, &logs
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	var once sync.Once
	stop = func() string {
		once.Do(func() {
			cancel()
			_ = cmd.Wait() // the server stops through the cancelled context
		})
		return logs.String()
	}
	t.Cleanup(func() { stop() })
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		res, err := http.Get("http://" + addr + "/livez")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return addr, rpcAddr, cmd.Process, stop
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not start: %v\n%s", err, stop())
		}
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}
