package migration_test

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Deln0r/ygo/protocol"
	"github.com/gorilla/websocket"

	"github.com/google/uuid"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// testLockOrder lets two changes that need the same rows meet in the middle.
// A third transaction holds a row until both wait, so the outcome does not
// depend on timing. Changes that lock in different orders deadlock: PostgreSQL
// aborts one, which then answers 500.
func testLockOrder(t *testing.T) {
	startStorage(t)
	// Upkeep of pages would wait for the rows held here too, and AwaitBlocked would count it.
	addr, _, _ := startServer(t, append([]string{"MAIL_MODE=local", "SMTP_ADDR=", "PAGE_UPKEEP_INTERVAL=1h", "PAGE_VERSION_INTERVAL=1h"}, generousLimits...)...)
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := identityAdmin{base: "http://" + addr, state: support.OpenState(t, cfg)}
	admin, _ := a.state.Role(t, "admin")
	a.adminRole = admin.ID
	seeded := signInAs(t, a.base, "admin@example.test", adminPassword)
	a.token = seeded.AccessToken

	request := func(method, path, body, token string, want int) func() error {
		return func() error {
			status, _, err := tryHTTP(t.Context(), a.base, method, path, body, token)
			if err == nil && status != want {
				err = fmt.Errorf("%s %s = %d, want %d", method, path, status, want)
			}
			return err
		}
	}
	seed := func() error {
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			return fmt.Errorf("seed: %w\n%s", err, out)
		}
		return nil
	}
	// meetAt starts first, then second, before it releases the row both need.
	meetAt := func(t *testing.T, release func(), first, second func() error) {
		t.Helper()
		results := make(chan error, 2)
		for i, change := range []func() error{first, second} {
			go func() { results <- change() }()
			a.state.AwaitBlocked(t, i+1)
		}
		release()
		for range 2 {
			if err := <-results; err != nil {
				t.Error(err)
			}
		}
	}
	// meet is meetAt for the row of table with id.
	meet := func(t *testing.T, table, id string, first, second func() error) {
		t.Helper()
		meetAt(t, a.state.HoldRow(t, table, id), first, second)
	}
	t.Run("news of an account that is busy", func(t *testing.T) {
		s := a.newWorkplace(t, "busy-actor", "BUSY")
		ada, adaToken := s.member(t, "busy-ada", s.roles(t)["Member"])
		item := s.newItem(t, s.list.ID, "Ship", "")
		a.state.DelayEvents(t, "comment.created")
		s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
		event := a.state.LatestEventOf(t, "comment.created")
		release := a.state.HoldRow(t, "users", s.w.OwnerID)
		a.state.MakeOutboxDue(t, event)
		a.state.AwaitBlocked(t, 1)
		// The delivery waits for the actor and holds up nobody's inbox meanwhile.
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		status, _, err := tryHTTP(ctx, a.base, "PATCH", s.path("inbox"), `{"groupKeys":["item:`+item.ID+`"],"isRead":true}`, adaToken)
		release()
		if err != nil || status != 200 {
			t.Errorf("a change of the inbox answers %d and %v, want 200 at once", status, err)
		}
		s.settle(t)
		s.requireArrived(t, adaToken, "mention BUSY-1")
	})
	// Somebody writes on a page or discusses it while something around it changes that decides whether they may.
	t.Run("a page and what is around it", func(t *testing.T) {
		s := a.newWorkplace(t, "around-pages", "AROUND")
		other, _ := s.team.project(t, s.owner, "ELSE", "", 201, "")
		member, guest := s.roles(t)["Member"], s.roles(t)["Guest"]
		// draft is a page with the text "text!" and the version "text", and bo, who writes on it.
		type draft struct {
			page                       wikiPage
			boID, bo, version, comment string
			editor                     *editor
		}
		writes := []string{"edit", "restore", "comment"}
		for i, c := range []struct {
			name string
			// change returns the row for which the change waits and its request.
			change func(p draft) (table, id string, request func() error)
			// answers are those to an edit, a restoration and a comment after the change. The first is a
			// refusal of the edit, or the code that ends the connection.
			answers [3]any
		}{
			{"a smaller role", func(p draft) (table, id string, _ func() error) {
				return "roles", guest.ID, request("PUT", s.path("scopes/"+s.w.ID+"/assignments/"+p.boID), assignmentBody([]workspaceRole{guest}, []workspaceRole{member}), s.owner, 200)
			}, [3]any{"READ_ONLY", 403, 201}},
			{"a move", func(p draft) (table, id string, _ func() error) {
				return "pages", p.page.ID, request("POST", s.path("pages/"+p.page.ID+"/move"), `{"updatedAt":"`+written(p.page.UpdatedAt)+`",`+inProject(other)+`}`, s.owner, 200)
			}, [3]any{"stored", 200, 201}},
			{"the Trash", func(p draft) (table, id string, _ func() error) {
				return "pages", p.page.ID, request("DELETE", s.path("pages/"+p.page.ID), "", s.owner, 204)
			}, [3]any{4404, 404, 404}},
			{"the end of the account", func(p draft) (table, id string, _ func() error) {
				return "work_item_comments", p.comment, request("DELETE", "users/"+p.boID, "", a.token, 204)
			}, [3]any{4403, 403, 403}},
		} {
			for j, write := range writes {
				for _, writeFirst := range []bool{true, false} {
					t.Run(fmt.Sprintf("%s and %s, write first %t", c.name, write, writeFirst), func(t *testing.T) {
						p := draft{page: s.newPage(t, s.owner, "Plan", inProject(s.project))}
						p.boID, p.bo = s.member(t, fmt.Sprintf("around-%d-%s-%t", i, write, writeFirst), member)
						p.editor = s.openEditor(t, a.base, p.bo, p.page)
						p.editor.save(t, paragraph("text"))
						p.version = s.nameVersion(t, s.owner, p.page, "First", 201, "").ID
						p.editor.save(t, typed(0, 4, "!"))
						p.comment = s.said(t, p.bo, onPage(p.page), "", "before").ID

						answer := c.answers[j]
						if writeFirst {
							answer = [3]any{"stored", 200, 201}[j]
						}
						var writing func() error
						text, threads := "text!", []string{"before"}
						hold := func() (release func()) { return a.state.HoldPageDocument(t, p.page.ID) }
						switch write {
						case "edit":
							update := protocol.EncodeSyncMessage(protocol.EncodeUpdate(changed(t, p.editor.doc, typed(0, 5, "?"))))
							writing = func() error { return p.editor.socket.WriteMessage(websocket.BinaryMessage, update) }
							if answer == "stored" {
								text = "text!?"
							}
						case "restore":
							writing = request("POST", s.path(versionPath(p.page, "/"+p.version+"/restore")), "{}", p.bo, answer.(int))
							if answer == 200 {
								text = "text"
							}
						case "comment":
							writing = request("POST", s.commentPath(onPage(p.page), "/comments"), `{"body":"after"}`, p.bo, answer.(int))
							hold = func() (release func()) { return a.state.HoldRow(t, "pages", p.page.ID) }
							if answer == 201 {
								threads = []string{"after", "before"}
							}
						}
						table, id, change := c.change(p)
						if writeFirst {
							meetAt(t, hold(), writing, change)
						} else {
							meet(t, table, id, change, writing)
						}
						if write == "edit" {
							if code, ends := answer.(int); ends {
								p.editor.awaitEnd(t, code)
							} else {
								p.editor.requireAnswer(t, answer.(string))
							}
						}

						// What was refused changed nothing, and nothing that was accepted got lost.
						for _, d := range s.trash(t, s.owner) {
							s.restore(t, s.owner, d.ID, "", 204, "")
						}
						if got := s.contentOf(t, s.owner, p.page).Text; got != text {
							t.Errorf("the page has the text %q, want %q", got, text)
						}
						bodies := []string{}
						for _, d := range s.threads(t, s.owner, onPage(p.page), "").Items {
							bodies = append(bodies, d.Comment.Body)
						}
						if !slices.Equal(bodies, threads) {
							t.Errorf("the threads are %q, want %q", bodies, threads)
						}
					})
				}
			}
		}
	})
	// The user wrote on the page of somebody else and added a file, and has nothing else there. The purge
	// removes these records in another order than the end of the account reaches them.
	t.Run("the end of an account and a purge of a page with its edits", func(t *testing.T) {
		s := a.newPageTeam(t, "purged-edits")
		for _, deletionFirst := range []bool{false, true} {
			id, token := s.team.member(t, fmt.Sprintf("purged-writer-%t", deletionFirst), s.roles(t)["Member"])
			p := s.newPage(t, s.owner, "Gone", inProject(s.project))
			s.openEditor(t, a.base, token, p).save(t, paragraph("text"))
			file := s.attachToPage(t, token, p, "notes.txt", "hello")
			end := request("DELETE", "users/"+id, "", a.token, 204)
			purge := request("DELETE", s.path("trash/"+s.discard(t, s.owner, "page", p.ID)), "", s.owner, 204)
			if deletionFirst {
				meet(t, "page_attachments", file.ID, end, purge)
			} else {
				meet(t, "page_attachments", file.ID, purge, end)
			}
		}
		s.requirePageTree(t, s.owner, "WRITE: Plan")
	})
	// Nothing in the project names the user but the files of a template that they made there, so only
	// these make the purge wait for them.
	t.Run("the end of an account and a purge of the files of its page template", func(t *testing.T) {
		for i, deletionFirst := range []bool{false, true} {
			s := a.newPageTeam(t, fmt.Sprintf("purged-templates-%d", i))
			files := []string{media("file", s.attachToPage(t, s.owner, s.page, "one.txt", "one").ID), media("file", s.attachToPage(t, s.owner, s.page, "two.txt", "two").ID)}
			s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, strings.Join(files, ",")))
			id, token := s.team.member(t, fmt.Sprintf("template-maker-%d", i), s.roles(t)["Admin"])
			s.newTemplate(t, token, "With files", ofPage(s.page)+","+ofProject(s.project))
			purge := request("DELETE", s.path("trash/"+s.discard(t, s.owner, "project", s.project.ID)), "", s.owner, 204)
			end := request("DELETE", "users/"+id, "", a.token, 204)
			if deletionFirst {
				meet(t, "users", id, end, purge)
			} else {
				meet(t, "users", id, purge, end)
			}
			s.requirePageTemplates(t, s.owner, "")
			s.requireTrash(t, s.owner)
		}
	})
	// The user made requests with files and has nothing else in the project. The purge removes these in another
	// order than the end of the account reaches them.
	t.Run("the end of an account and a purge of its intake requests", func(t *testing.T) {
		for i, deletionFirst := range []bool{false, true} {
			s := a.newWorkplace(t, fmt.Sprintf("purged-intake-%d", i), "TAKEN")
			f := s.newForm(t, "Report", "optional")
			id, token := s.member(t, fmt.Sprintf("purged-asker-%d", i), s.roles(t)["Member"])
			q, _ := s.sendRequest(t, token, f, "One", `"withAttachments":true`, 201, "")
			s.sendIntakeFile(t, token, q.ID, "one.txt", "one")
			s.handOver(t, token, q.ID, 200, "")
			s.sendRequest(t, token, f, "Two", "", 201, "")
			purge := request("DELETE", s.path("trash/"+s.discard(t, s.owner, "project", s.project.ID)), "", s.owner, 204)
			end := request("DELETE", "users/"+id, "", a.token, 204)
			if deletionFirst {
				meet(t, "users", id, end, purge)
			} else {
				meet(t, "users", id, purge, end)
			}
			s.requireTrash(t, s.owner)
		}
	})
	// The user reviewed the requests of somebody else and has nothing else in the project. The purge of a work item
	// changes the requests that name it, also those of their author in another order.
	t.Run("the end of an account and a purge of what it reviewed", func(t *testing.T) {
		for i, deletionFirst := range []bool{false, true} {
			for _, purges := range []string{"project", "work_item"} {
				s := a.newIntakeTeam(t, fmt.Sprintf("purged-review-%d-%s", i, purges[:4]), "JUDGE")
				name := fmt.Sprintf("purged-judge-%d-%s", i, purges[:4])
				id, token := s.member(t, name, s.roles(t)["Admin"])
				first, second := s.asked(t, "One"), s.asked(t, "Two")
				first, _ = s.triage(t, token, first, "needs_information", `"message":"Which?"`, 200, "")
				s.reply(t, s.asker, first.ID, "This", 201, "")
				accepted, _, _ := s.accept(t, s.owner, s.readRequest(t, s.owner, first.ID, 200, ""), "", 200, "")
				s.triage(t, token, second, "duplicate", `"duplicateItemId":"`+accepted.WorkItem.ID+`"`, 200, "")
				s.settle(t)
				target := map[string]string{"project": s.project.ID, "work_item": accepted.WorkItem.ID}[purges]
				ended := map[string]string{"project": id, "work_item": s.askerID}[purges]
				purge := request("DELETE", s.path("trash/"+s.discard(t, s.owner, purges, target)), "", s.owner, 204)
				end := request("DELETE", "users/"+ended, "", a.token, 204)
				if deletionFirst {
					meet(t, "users", ended, end, purge)
				} else {
					meet(t, "users", ended, purge, end)
				}
				s.requireTrash(t, s.owner)
			}
		}
	})
	// Whoever is faster, the other waits: the end of an account, and its question or its acceptance.
	t.Run("the end of an account and what it decides", func(t *testing.T) {
		for i, deletionFirst := range []bool{false, true} {
			for j, rest := range []string{"triage", "accept", "messages"} {
				s := a.newIntakeTeam(t, fmt.Sprintf("racing-review-%d-%d", i, j), "HASTE")
				id, token := s.member(t, fmt.Sprintf("racing-judge-%d-%d", i, j), s.roles(t)["Admin"])
				q := s.asked(t, "One")
				body := map[string]string{"triage": `{"updatedAt":"` + written(q.UpdatedAt) + `","status":"needs_information","message":"Which?"}`,
					"accept": `{"updatedAt":"` + written(q.UpdatedAt) + `"}`, "messages": `{"body":"Hello"}`}[rest]
				status := map[string]int{"triage": 200, "accept": 200, "messages": 201}[rest]
				if deletionFirst {
					status = 403
				}
				decision, end := request("POST", s.requestPath(q.ID, "/"+rest), body, token, status), request("DELETE", "users/"+id, "", a.token, 204)
				if deletionFirst {
					meet(t, "users", id, end, decision)
				} else {
					meet(t, "users", id, decision, end)
				}
				s.readRequest(t, s.owner, q.ID, 200, "")
			}
		}
	})
	// The user published a page of somebody else and withdrew it once, and has nothing else in the project.
	t.Run("the end of an account and a purge of what it published", func(t *testing.T) {
		a.allowPublic(t, true, 0)
		defer a.allowPublic(t, false, 0)
		for i, deletionFirst := range []bool{false, true} {
			s := a.newPageTeam(t, fmt.Sprintf("purged-publication-%d", i))
			id, token := s.team.member(t, fmt.Sprintf("purged-publisher-%d", i), s.roles(t)["Admin"])
			s.publish(t, token, s.page, 200, "")
			s.unpublish(t, token, s.page, 200, "")
			s.publish(t, token, s.page, 200, "")
			purge := request("DELETE", s.path("trash/"+s.discard(t, s.owner, "project", s.project.ID)), "", s.owner, 204)
			end := request("DELETE", "users/"+id, "", a.token, 204)
			if deletionFirst {
				meet(t, "users", id, end, purge)
			} else {
				meet(t, "users", id, purge, end)
			}
			s.requireTrash(t, s.owner)
		}
	})
	// The user published a form of somebody else and withdrew it once, and has nothing else in the project.
	t.Run("the end of an account and a purge of the form that it published", func(t *testing.T) {
		a.allowPublic(t, true, 0)
		defer a.allowPublic(t, false, 0)
		for i, deletionFirst := range []bool{false, true} {
			s := a.newWorkplace(t, fmt.Sprintf("purged-form-%d", i), "PURGEFM")
			f := s.newForm(t, "Report", "none")
			id, token := s.member(t, fmt.Sprintf("purged-opener-%d", i), s.roles(t)["Admin"])
			s.publishForm(t, token, f, 200, "")
			s.withdrawForm(t, token, f, 200, "")
			sendPublicForm(t, a.base, s.publishForm(t, token, f, 200, ""), uuid.NewString(), "Anonymous", "", 200, "")
			purge := request("DELETE", s.path("trash/"+s.discard(t, s.owner, "project", s.project.ID)), "", s.owner, 204)
			end := request("DELETE", "users/"+id, "", a.token, 204)
			if deletionFirst {
				meet(t, "users", id, end, purge)
			} else {
				meet(t, "users", id, purge, end)
			}
			s.requireTrash(t, s.owner)
		}
	})
	// Whoever is faster, the other waits: a request without an account, and what closes its form meanwhile.
	t.Run("an anonymous request and either gate", func(t *testing.T) {
		s := a.newWorkplace(t, "racing-gates", "GATED")
		want := []string{}
		for i, requestFirst := range []bool{true, false} {
			for _, gate := range []string{"withdrawal", "switch", "edit"} {
				a.allowPublic(t, true, 0)
				f := s.newForm(t, fmt.Sprintf("Report %s %d", gate, i), "none")
				link := s.publishForm(t, s.owner, f, 200, "")
				managerID, manager := s.member(t, fmt.Sprintf("racing-editor-%s-%d", gate, i))
				s.assign(t, s.project.ID, managerID, s.role(t, fmt.Sprintf("Editor %s %d", gate, i), all("folder.view", "intake.manage")...))
				closing := map[string]func() error{
					"withdrawal": request("POST", s.formPath(s.project.ID, "/"+f.ID+"/withdraw"), "", s.owner, 200),
					"switch":     request("PUT", "settings/public-sharing", enabledBody(false), a.token, 200),
					"edit":       request("PATCH", s.formPath(s.project.ID, "/"+f.ID), `{"updatedAt":"`+written(f.UpdatedAt)+`","name":"Password"}`, manager, 200),
				}[gate]
				status := map[bool]int{true: 200, false: 404}[requestFirst]
				sending := request("POST", "public/intake-forms/submit", `{"token":"`+link+`","requestKey":"`+uuid.NewString()+`","title":"Late"}`, "", status)
				if requestFirst {
					meet(t, "workspaces", s.w.ID, sending, closing)
					want = append([]string{"Late through " + f.Name + " to List"}, want...)
				} else if gate == "switch" {
					meetAt(t, a.state.HoldSettings(t), closing, sending)
				} else {
					meet(t, "workspaces", s.w.ID, closing, sending)
				}
				s.requireQueue(t, s.owner, "", len(want), want...)
				s.withdrawForm(t, s.owner, f, 200, "")
			}
		}
		a.allowPublic(t, false, 0)
	})
	// The user published views of somebody else and has nothing else in the project.
	t.Run("the end of an account and of the views that it published", func(t *testing.T) {
		a.allowPublic(t, true, 0)
		defer a.allowPublic(t, false, 0)
		s := a.newWorkplace(t, "purged-views", "PURGEVW")
		for i, c := range []struct {
			name string
			// end returns the request that takes the views away.
			end func(folder node, v itemTab) func() error
		}{
			{"deletion", func(_ node, v itemTab) func() error {
				return request("DELETE", s.path("work-item-views/"+v.ID), "", s.owner, 204)
			}},
			{"purge", func(folder node, _ itemTab) func() error {
				return request("DELETE", s.path("trash/"+s.discard(t, s.owner, "folder", folder.ID)), "", s.owner, 204)
			}},
		} {
			for j, deletionFirst := range []bool{false, true} {
				id, token := s.member(t, fmt.Sprintf("purged-views-%s-%d", c.name, j), s.roles(t)["Admin"])
				folder := s.folder(t, s.project, fmt.Sprintf("Folder %d%d", i, j), "")
				v := s.newTab(t, s.owner, "View", `"folderId":"`+folder.ID+`","visibility":"shared"`)
				s.publishTab(t, token, v, 200, "")
				s.withdrawTab(t, token, v, 200, "")
				s.publishTab(t, token, v, 200, "")
				taking, end := c.end(folder, v), request("DELETE", "users/"+id, "", a.token, 204)
				if deletionFirst {
					meet(t, "users", id, end, taking)
				} else {
					meet(t, "users", id, taking, end)
				}
				s.readTab(t, s.owner, v.ID, 404, "NOT_FOUND")
			}
		}
	})
	// Whoever is faster, the other waits: a withdrawal, and the end of the account that published the page.
	t.Run("the end of an account and a withdrawal of what it published", func(t *testing.T) {
		a.allowPublic(t, true, 0)
		defer a.allowPublic(t, false, 0)
		for i, deletionFirst := range []bool{false, true} {
			s := a.newPageTeam(t, fmt.Sprintf("racing-publication-%d", i))
			id, token := s.team.member(t, fmt.Sprintf("racing-publisher-%d", i), s.roles(t)["Admin"])
			s.publish(t, token, s.page, 200, "")
			end, withdrawal := request("DELETE", "users/"+id, "", a.token, 204), request("POST", s.path("pages/"+s.page.ID+"/withdraw"), "", s.owner, 200)
			publication := a.state.CurrentPublication(t, s.page.ID)
			if deletionFirst {
				meet(t, "publications", publication, end, withdrawal)
			} else {
				meet(t, "publications", publication, withdrawal, end)
			}
			s.requirePublications(t, s.owner, s.page, fmt.Sprintf("withdrawn by racing-publication-%d", i), "published")
		}
	})
	// Whoever is faster, the other waits: the end of an account that is asking for something, and a form that
	// closes meanwhile.
	t.Run("a request and the end of its author or of its form", func(t *testing.T) {
		s := a.newWorkplace(t, "racing-intake", "RACE")
		for i, c := range []struct {
			requestFirst  bool
			after, closed int
		}{{true, 201, 201}, {false, 403, 409}} {
			f := s.newForm(t, fmt.Sprintf("Report %d", i), "none")
			id, token := s.member(t, fmt.Sprintf("racing-asker-%d", i), s.roles(t)["Member"])
			asking := func(token string, want int) func() error {
				return request("POST", s.formPath(s.project.ID, "/"+f.ID+"/requests"), `{"requestKey":"`+uuid.NewString()+`","title":"Late"}`, token, want)
			}
			end := request("DELETE", "users/"+id, "", a.token, 204)
			closing := request("POST", s.formPath(s.project.ID, "/"+f.ID+"/archive"), `{"updatedAt":"`+written(f.UpdatedAt)+`"}`, s.owner, 200)
			if c.requestFirst {
				meet(t, "users", id, asking(token, c.after), end)
				meet(t, "workspaces", s.w.ID, asking(s.owner, c.closed), closing)
			} else {
				meet(t, "users", id, end, asking(token, c.after))
				meet(t, "workspaces", s.w.ID, closing, asking(s.owner, c.closed))
			}
		}
		s.requireQueue(t, s.owner, "", 2, "Late through Report 0 to List by racing-intake", "Late through Report 0 to List")
	})
	const rounds = 3

	for round := range rounds {
		// Each issuer replaces an invitation of their own, which their deletion
		// has to change as well.
		issuer := func(t *testing.T, name string) (id, token, invitationID, body string) {
			t.Helper()
			name = fmt.Sprintf("%s%d", name, round)
			u := a.create(t, name, a.adminRole)
			token = a.signIn(t, name).AccessToken
			body = `{"email":"` + name + `@invited.test"}`
			b, _ := apiHTTP(t, a.base, "POST", "invitations", body, token, 201, "")
			return u.ID, token, decoded[issued](t, b).Invitation.ID, body
		}
		t.Run("an invitation, then the deletion of its issuer", func(t *testing.T) {
			id, token, invitationID, body := issuer(t, "issuing")
			meet(t, "invitations", invitationID,
				request("POST", "invitations", body, token, 201), request("DELETE", "users/"+id, "", a.token, 204))
		})
		t.Run("the deletion of an issuer, then their invitation", func(t *testing.T) {
			id, token, invitationID, body := issuer(t, "deleted")
			meet(t, "invitations", invitationID,
				request("DELETE", "users/"+id, "", a.token, 204), request("POST", "invitations", body, token, 401))
		})
		t.Run("a role assignment, then the seed", func(t *testing.T) {
			assign := request("PATCH", "users/"+seeded.User.ID, `{"roleIds":["`+a.adminRole+`"]}`, a.token, 200)
			meet(t, "users", seeded.User.ID, assign, seed)
		})
		t.Run("a role assignment, then a first grant", func(t *testing.T) {
			b, _ := apiHTTP(t, a.base, "POST", "roles", fmt.Sprintf(`{"name":"assigned%d","permissions":[]}`, round), a.token, 201, "")
			role := decoded[account](t, b).ID
			u := a.create(t, fmt.Sprintf("assigned%d", round), role)
			meet(t, "users", u.ID,
				request("PATCH", "users/"+u.ID, `{"roleIds":["`+role+`"]}`, a.token, 200),
				request("PATCH", "roles/"+role, `{"permissions":["users:read"]}`, a.token, 200))
			if got, want := decoded[account](t, a.read(t, u)).held(), fmt.Sprintf("administrator[assigned%d] staff[]", round); got != want {
				t.Errorf("user holds %s, want %s", got, want)
			}
		})
		// A workspace must not get an owner who stops being eligible meanwhile.
		t.Run("the end of an owner, then a workspace for them", func(t *testing.T) {
			for name, end := range map[string]func(id string) func() error{
				"disabled": func(id string) func() error {
					return request("PUT", "users/"+id+"/identities/staff", `{"enabled":false}`, a.token, 200)
				},
				"deleted": func(id string) func() error { return request("DELETE", "users/"+id, "", a.token, 204) },
			} {
				name = fmt.Sprintf("owner-%s-%d", name, round)
				u := a.create(t, name)
				meet(t, "users", u.ID, end(u.ID), request("POST", "workspaces", workspaceBody(name, name), a.token, 409))
			}
		})
		// Each invitation is a row that the change and the deletion both need.
		t.Run("the end of an account and a change of its participation", func(t *testing.T) {
			host := fmt.Sprintf("host-%d", round)
			a.create(t, host)
			w := a.newWorkspace(t, host, host)
			hostToken := a.signIn(t, host).AccessToken
			path := "workspaces/" + w.ID
			for name, c := range map[string]struct {
				member             bool
				first, afterwards  int // the status before and after the deletion
				method, path, body string
				byInvitee          bool
			}{
				"accept": {first: 200, afterwards: 403, method: "POST", path: "workspace-invitations/{invitation}/accept", byInvitee: true},
				"leave":  {member: true, first: 204, afterwards: 404, method: "POST", path: path + "/leave", byInvitee: true},
				"remove": {member: true, first: 204, afterwards: 404, method: "DELETE", path: path + "/members/{user}"},
				"invite": {first: 201, afterwards: 201, method: "POST", path: path + "/invitations", body: `{"email":"{name}@people.test"}`},
			} {
				for _, deletionFirst := range []bool{false, true} {
					guest := fmt.Sprintf("%s-%t-%d", name, deletionFirst, round)
					u := a.create(t, guest)
					i := a.invite(t, hostToken, w.ID, guest)
					token := hostToken
					if c.byInvitee {
						token = a.signIn(t, guest).AccessToken
					}
					if c.member {
						a.state.AddMember(t, w.ID, u.ID)
					}
					fill := strings.NewReplacer("{invitation}", i.ID, "{user}", u.ID, "{name}", guest)
					change := func(want int) func() error {
						return request(c.method, fill.Replace(c.path), fill.Replace(c.body), token, want)
					}
					end := request("DELETE", "users/"+u.ID, "", a.token, 204)
					if deletionFirst {
						meet(t, "workspace_invitations", i.ID, end, change(c.afterwards))
					} else {
						meet(t, "workspace_invitations", i.ID, change(c.first), end)
					}
				}
			}
			a.requireMembers(t, hostToken, w.ID, host)
		})
		// The deletion changes the comment and the reaction of the account in either order.
		t.Run("the end of an account and the deletion of its comment", func(t *testing.T) {
			s := a.newWorkplace(t, fmt.Sprintf("commented-%d", round), "TALK")
			item := s.newItem(t, s.list.ID, "Ship", "")
			for _, deletionFirst := range []bool{false, true} {
				id, token := s.member(t, fmt.Sprintf("commenting-%t-%d", deletionFirst, round), s.roles(t)["Member"])
				c := s.said(t, token, item.ID, "", "mine")
				s.react(t, token, "PUT", item.ID, c.ID, "heart", 200, "")
				remove := request("DELETE", s.commentPath(item.ID, "/comments/"+c.ID), "", s.owner, 204)
				end := request("DELETE", "users/"+id, "", a.token, 204)
				if deletionFirst {
					meet(t, "work_item_comments", c.ID, end, remove)
				} else {
					meet(t, "work_item_comments", c.ID, remove, end)
				}
			}
		})
		// A deletion ends the membership that a save needs.
		t.Run("the end of an account and a save of its navigation", func(t *testing.T) {
			host := fmt.Sprintf("arranged-%d", round)
			a.create(t, host)
			w := a.newWorkspace(t, host, host)
			for _, saved := range []bool{false, true} {
				for _, deletionFirst := range []bool{false, true} {
					guest := fmt.Sprintf("arranging-%t-%t-%d", saved, deletionFirst, round)
					u := a.create(t, guest)
					a.state.AddMember(t, w.ID, u.ID)
					token := a.signIn(t, guest).AccessToken
					save := func(want int) func() error {
						return request("PATCH", navigationPath(w.ID), `{"collapsed":true}`, token, want)
					}
					end := request("DELETE", "users/"+u.ID, "", a.token, 204)
					hold := func() (release func()) {
						return a.state.HoldRow(t, "workspace_memberships", a.state.MembershipID(t, w.ID, u.ID))
					}
					if saved {
						if err := save(200)(); err != nil {
							t.Fatal(err)
						}
						hold = func() (release func()) { return a.state.HoldNavigation(t, w.ID, u.ID) }
					}
					if deletionFirst {
						meetAt(t, hold(), end, save(404))
					} else {
						meetAt(t, hold(), save(200), end)
					}
				}
			}
		})
		t.Run("a first grant, then an invitation between two holders", func(t *testing.T) {
			b, _ := apiHTTP(t, a.base, "POST", "roles", fmt.Sprintf(`{"name":"holding%d","permissions":[]}`, round), a.token, 201, "")
			role := decoded[account](t, b).ID
			// The invited user is the older one, whom the grant locks first.
			guest, host := fmt.Sprintf("holding-guest-%d", round), fmt.Sprintf("holding-host-%d", round)
			invited := a.create(t, guest, role)
			a.create(t, host, role)
			w := a.newWorkspace(t, host, host)
			meet(t, "users", invited.ID,
				request("PATCH", "roles/"+role, `{"permissions":["users:read"]}`, a.token, 200),
				request("POST", "workspaces/"+w.ID+"/invitations", `{"email":"`+guest+`@people.test"}`, a.signIn(t, host).AccessToken, 201))
		})
		// The former owner is the older one, whom the grant locks first.
		t.Run("a first grant, then a transfer between two holders", func(t *testing.T) {
			b, _ := apiHTTP(t, a.base, "POST", "roles", fmt.Sprintf(`{"name":"succeeding%d","permissions":[]}`, round), a.token, 201, "")
			role := decoded[account](t, b).ID
			former, heir := fmt.Sprintf("succeeding-former-%d", round), fmt.Sprintf("succeeding-heir-%d", round)
			owner, successor := a.create(t, former, role), a.create(t, heir, role)
			w := a.newWorkspace(t, former, former)
			a.state.AddMember(t, w.ID, successor.ID)
			meet(t, "users", owner.ID,
				request("PATCH", "roles/"+role, `{"permissions":["users:read"]}`, a.token, 200),
				request("POST", "workspaces/"+w.ID+"/transfer-ownership", successorBody(successor.ID), a.signIn(t, former).AccessToken, 200))
		})
		t.Run("the end of an account and an assignment for it", func(t *testing.T) {
			host := fmt.Sprintf("assigning-host-%d", round)
			s := a.newTeam(t, host)
			body := assignmentBody([]workspaceRole{s.roles(t)["Guest"]}, nil)
			for _, deletionFirst := range []bool{false, true} {
				id, _ := s.member(t, fmt.Sprintf("assigned-%t-%d", deletionFirst, round))
				path, end := s.path("scopes/"+s.w.ID+"/assignments/"+id), request("DELETE", "users/"+id, "", a.token, 204)
				if deletionFirst {
					meet(t, "users", id, end, request("PUT", path, body, s.owner, 404))
				} else {
					meet(t, "users", id, request("PUT", path, body, s.owner, 200), end)
				}
			}
			s.requireHeld(t, host+" "+s.w.ID+" Owner")
		})
		// Both change every folder and list that the user created.
		t.Run("the end of an account and a purge of its work", func(t *testing.T) {
			s := a.newTeam(t, fmt.Sprintf("purging-host-%d", round))
			for i, deletionFirst := range []bool{false, true} {
				id, author := s.member(t, fmt.Sprintf("purged-%t-%d", deletionFirst, round), s.roles(t)["Admin"])
				p, _ := s.project(t, author, fmt.Sprintf("GONE%d", i), "", 201, "")
				var last node
				for range 5 {
					last, _ = s.add(t, author, "list", p.ID, "Work", "", 201, "")
				}
				path := s.path("trash/" + s.discard(t, author, "project", p.ID))
				end, purge := request("DELETE", "users/"+id, "", a.token, 204), request("DELETE", path, "", s.owner, 204)
				if deletionFirst {
					meet(t, "project_nodes", last.ID, end, purge)
				} else {
					meet(t, "project_nodes", last.ID, purge, end)
				}
			}
			s.requireTree(t, s.owner)
		})
		// Both change every page that the user owns below another one, and who was selected for it.
		t.Run("the end of an account and a change of its pages", func(t *testing.T) {
			s := a.newTeam(t, fmt.Sprintf("writing-host-%d", round))
			p, _ := s.project(t, s.owner, "BOOK", "", 201, "")
			other, _ := s.project(t, s.owner, "SHELF", "", 201, "")
			for _, deletionFirst := range []bool{false, true} {
				for name, change := range map[string]func(top wikiPage) (method, path, body string){
					"move": func(top wikiPage) (method, path, body string) {
						return "POST", "pages/" + top.ID + "/move", `{"updatedAt":"` + written(top.UpdatedAt) + `",` + inProject(other) + `}`
					},
					"share": func(top wikiPage) (method, path, body string) {
						return "PUT", "pages/" + top.ID + "/sharing", `{"updatedAt":"` + written(top.UpdatedAt) + `","visibility":"inherited"}`
					},
				} {
					id, author := s.member(t, fmt.Sprintf("writer-%s-%t-%d", name, deletionFirst, round))
					top := s.newPage(t, s.owner, "Top", inProject(p))
					s.share(t, s.owner, top, "restricted", []string{selecting(id, "page.edit")}, 200, "")
					top = s.open(t, s.owner, top, 200, "")
					var last wikiPage
					for range 5 {
						last = s.newPage(t, author, "Below", inPage(top))
					}
					method, path, body := change(top)
					end, changing := request("DELETE", "users/"+id, "", a.token, 204), request(method, s.path(path), body, s.owner, 200)
					if deletionFirst {
						meet(t, "pages", last.ID, end, changing)
					} else {
						meet(t, "pages", last.ID, changing, end)
					}
					if got := s.open(t, s.owner, last, 200, ""); got.Owner != nil {
						t.Errorf("%s: the page belongs to %+v, want nobody", name, got.Owner)
					}
				}
			}
		})
		// The user is the author of what changes, and leads the project.
		t.Run("the end of an account and a change of its work", func(t *testing.T) {
			s := a.newTeam(t, fmt.Sprintf("changing-host-%d", round))
			for i, c := range []struct {
				name string
				// change returns the table and the ID of the row that it needs, and the request.
				change func(p project, folder, list, last node) (table, id, method, path, body string)
			}{
				{"move", func(_ project, _, list, last node) (table, id, method, path, body string) {
					return "project_nodes", last.ID, "POST", "lists/" + last.ID + "/move", moveBody(last, "", list.ID)
				}},
				{"rename", func(_ project, _, list, _ node) (table, id, method, path, body string) {
					return "project_nodes", list.ID, "PATCH", "lists/" + list.ID, `{"updatedAt":"` + written(list.UpdatedAt) + `","name":"Renamed","icon":"star"}`
				}},
				{"restrict", func(_ project, folder, _, _ node) (table, id, method, path, body string) {
					return "project_nodes", folder.ID, "PUT", "folders/" + folder.ID + "/restriction", restrictionBody(folder, true)
				}},
				{"edit", func(p project, _, _, _ node) (table, id, method, path, body string) {
					return "projects", p.ID, "PATCH", "projects/" + p.ID, `{"updatedAt":"` + written(p.UpdatedAt) + `","name":"Renamed"}`
				}},
				{"archive", func(p project, _, _, _ node) (table, id, method, path, body string) {
					return "projects", p.ID, "POST", "projects/" + p.ID + "/archive", `{"updatedAt":"` + written(p.UpdatedAt) + `"}`
				}},
				{"unarchive", func(p project, _, _, _ node) (table, id, method, path, body string) {
					p = s.archive(t, s.owner, p, true, 200, "")
					return "projects", p.ID, "POST", "projects/" + p.ID + "/unarchive", `{"updatedAt":"` + written(p.UpdatedAt) + `"}`
				}},
			} {
				for j, deletionFirst := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s, deletion first %t", c.name, deletionFirst), func(t *testing.T) {
						authorID, author := s.member(t, fmt.Sprintf("changed-%s-%t-%d", c.name, deletionFirst, round), s.roles(t)["Admin"])
						p, _ := s.project(t, author, fmt.Sprintf("WORK%d%d", i, j), `"defaultAssigneeId":"`+authorID+`"`, 201, "")
						folder, _ := s.add(t, author, "folder", p.ID, "Folder", "", 201, "")
						list, _ := s.add(t, author, "list", p.ID, "List", "", 201, "")
						last, _ := s.add(t, author, "list", p.ID, "Last", "", 201, "")
						table, id, method, path, body := c.change(p, folder, list, last)
						end, change := request("DELETE", "users/"+authorID, "", a.token, 204), request(method, s.path(path), body, s.owner, 200)
						if deletionFirst {
							meet(t, table, id, end, change)
						} else {
							meet(t, table, id, change, end)
						}
						b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID), "", s.owner, 200, "")
						if got := decoded[project](t, b); got.LeadID != "" || got.DefaultAssigneeID != "" {
							t.Errorf("the project is led by %q and assigned to %q, want nobody", got.LeadID, got.DefaultAssigneeID)
						}
					})
				}
			}
		})
		// The user created several work items, is assigned to them and is in their history.
		t.Run("the end of an account and a change of its work items", func(t *testing.T) {
			s := a.newTeam(t, fmt.Sprintf("item-host-%d", round))
			// above nests all work items of the list below a new one.
			above := func(l stockedList) workItem {
				items := s.foundItems(t, s.owner, "listId="+l.list.ID)
				parent := s.newItem(t, l.list.ID, "Parent", "")
				for _, i := range items {
					s.nest(t, s.owner, i, parent.ID, 200, "")
				}
				return s.readItem(t, s.owner, parent.ID)
			}
			for i, c := range []struct {
				name   string
				status int
				// change returns the request that needs the row of the last work item.
				change func(l stockedList, w, next workflow, last workItem) (method, path, body string)
			}{
				{"edit", 200, func(l stockedList, _, _ workflow, last workItem) (method, path, body string) {
					return "PATCH", "work-items/" + last.ID, `{"updatedAt":"` + written(last.UpdatedAt) + `","title":"Renamed","assignees":[],"primaryAssigneeId":""}`
				}},
				{"override", 200, func(l stockedList, w, next workflow, _ workItem) (method, path, body string) {
					return "PATCH", "lists/" + l.list.ID, `{"updatedAt":"` + written(l.list.UpdatedAt) + `",` + mapping(t, w, next, [2]string{"Pending", "Pending"}) + `}`
				}},
				{"default", 200, func(l stockedList, w, next workflow, _ workItem) (method, path, body string) {
					return "PATCH", "projects/" + l.project.ID, `{"updatedAt":"` + written(l.project.UpdatedAt) + `",` + mapping(t, w, next, [2]string{"Pending", "Pending"}) + `}`
				}},
				{"retirement", 200, func(_ stockedList, w, _ workflow, _ workItem) (method, path, body string) {
					return "POST", "workflows/" + w.ID + "/retirement", `{"updatedAt":"` + written(w.UpdatedAt) + `","impactRevision":"` +
						s.foresee(t, s.owner, w, "Pending").ImpactRevision + `","statuses":[` + replacing(w.status(t, "Pending"), w.status(t, "Done")) + `]}`
				}},
				{"discard", 204, func(l stockedList, _, _ workflow, _ workItem) (method, path, body string) {
					return "DELETE", "lists/" + l.list.ID, ""
				}},
				{"move", 200, func(l stockedList, w, _ workflow, _ workItem) (method, path, body string) {
					there := s.itemsIn(t, "TO"+l.project.Identifier, w)
					// Only the cycle gets lost, so the end of the account changes no decision.
					s.enableEvery(t, "lists/"+there.list.ID)
					items := s.foundItems(t, s.owner, "listId="+l.list.ID)
					impact, _ := s.foreseeMove(t, s.owner, there.list.ID, 200, "", items...)
					return "POST", "work-item-moves", relocationBody(there.list.ID, impact.Revision, acceptingLoss, items...)
				}},
				{"commit", 200, func(l stockedList, _, _ workflow, _ workItem) (method, path, body string) {
					items := s.foundItems(t, s.owner, "listId="+l.list.ID)
					return "POST", "projects/" + l.project.ID + "/cycles/" + s.newCycle(t, l.project.ID, "Next", "2027-02-01", "2027-02-28").ID + "/items", `{"itemIds":` + jsonList(itemIDs(items...)) + `}`
				}},
				{"withdraw", 204, func(l stockedList, _, _ workflow, last workItem) (method, path, body string) {
					return "DELETE", "projects/" + l.project.ID + "/cycles/" + s.cycles(t, s.owner, l.project.ID)[0].ID + "/items/" + last.ID, ""
				}},
				{"carry", 200, func(l stockedList, _, _ workflow, _ workItem) (method, path, body string) {
					c := s.cycles(t, s.owner, l.project.ID)[0]
					s.startCycle(t, s.owner, l.project.ID, c.ID, 200, "")
					return "POST", "projects/" + l.project.ID + "/cycles/" + c.ID + "/close", into(s.newCycle(t, l.project.ID, "Next", "2027-02-01", "2027-02-28"))
				}},
				{"several", 200, func(l stockedList, w, _ workflow, last workItem) (method, path, body string) {
					// The other project has a larger ID, and its work item comes first.
					other := s.itemsIn(t, "BY"+l.project.Identifier, w)
					away := s.newItem(t, other.list.ID, "Away", "")
					return "POST", "work-item-edits", editsBody(`"title":"Renamed","assignees":[],"primaryAssigneeId":""`, append([]workItem{away}, s.foundItems(t, s.owner, "listId="+l.list.ID)...)...)
				}},
				{"shelve", 200, func(l stockedList, _, _ workflow, _ workItem) (method, path, body string) {
					parent := above(l)
					return "POST", "work-items/" + parent.ID + "/archive", `{"updatedAt":"` + written(parent.UpdatedAt) + `"}`
				}},
				{"bin", 204, func(l stockedList, _, _ workflow, _ workItem) (method, path, body string) {
					return "DELETE", "work-items/" + above(l).ID, ""
				}},
				{"return", 204, func(l stockedList, _, _ workflow, _ workItem) (method, path, body string) {
					return "POST", "trash/" + s.discard(t, s.owner, "work_item", above(l).ID) + "/restore", ""
				}},
				{"clear", 204, func(l stockedList, _, _ workflow, _ workItem) (method, path, body string) {
					return "DELETE", "trash/" + s.discard(t, s.owner, "work_item", above(l).ID), ""
				}},
				{"purge", 204, func(l stockedList, _, _ workflow, _ workItem) (method, path, body string) {
					return "DELETE", "trash/" + s.discard(t, s.owner, "list", l.list.ID), ""
				}},
			} {
				for j, deletionFirst := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s, deletion first %t", c.name, deletionFirst), func(t *testing.T) {
						authorID, author := s.member(t, fmt.Sprintf("item-%s-%t-%d", c.name, deletionFirst, round), s.roles(t)["Admin"])
						w, next := s.delivery(t, fmt.Sprintf("Former %d%d", i, j)), s.delivery(t, fmt.Sprintf("Next %d%d", i, j))
						l := s.itemsIn(t, fmt.Sprintf("ITEM%d%d", i, j), w)
						reviewer, team := s.field(t, fmt.Sprintf("reviewer_%d%d", i, j), "Reviewer", "user", ""), s.field(t, fmt.Sprintf("team_%d%d", i, j), "Team", "users", "")
						s.enable(t, "lists/"+l.list.ID, activation(reviewer, true, false, `"`+authorID+`"`), activation(team, true, false, `["`+authorID+`"]`))
						var last workItem
						for range 5 {
							last, _ = s.addItem(t, author, l.list.ID, "Work", assignment(authorID, authorID), 201, "")
						}
						planned, _ := s.cycle(t, author, l.project.ID, "January", "2027-01-01", "2027-01-31", "", 201, "")
						s.commit(t, author, l.project.ID, planned, itemIDs(s.foundItems(t, author, "listId="+l.list.ID)...), 200, "")
						last = s.readItem(t, s.owner, last.ID)
						method, path, body := c.change(l, w, next, last)
						end, change := request("DELETE", "users/"+authorID, "", a.token, 204), request(method, s.path(path), body, s.owner, c.status)
						if deletionFirst {
							meet(t, "work_items", last.ID, end, change)
						} else {
							meet(t, "work_items", last.ID, change, end)
						}
					})
				}
			}
		})
		// Disabling a Staff identity pauses the timer that somebody else changes.
		t.Run("the end of a Staff identity and a change of its timer", func(t *testing.T) {
			s := a.newTimedWorkplace(t, fmt.Sprintf("timing-host-%d", round), "TIMED")
			for _, archives := range []bool{false, true} {
				for _, endFirst := range []bool{false, true} {
					id, token := s.member(t, fmt.Sprintf("timing-%t-%t-%d", archives, endFirst, round), s.roles(t)["Member"])
					item := s.newItem(t, s.list.ID, "Ship", "")
					timer := s.startTimer(t, token, item.ID, "", 201, "")
					end := request("PUT", "users/"+id+"/identities/staff", enabledBody(false), a.token, 200)
					change := request("POST", s.path("work-items/"+item.ID+"/archive"), `{"updatedAt":"`+written(item.UpdatedAt)+`"}`, s.owner, 200)
					if !archives {
						status := 200
						if endFirst {
							status = 409 // The pause is newer than what the change started from.
						}
						change = request("PATCH", s.path("work-items/"+item.ID+"/time-entries/"+timer.ID), `{"updatedAt":"`+written(timer.UpdatedAt)+`","description":"Review"}`, s.owner, status)
					}
					if endFirst {
						meet(t, "time_entries", timer.ID, end, change)
					} else {
						meet(t, "time_entries", timer.ID, change, end)
					}
					if left := s.time(t, s.owner, item.ID, "").Items; len(left) != 1 || left[0].State != "paused" {
						t.Errorf("the time is %+v, want a paused timer", left)
					}
				}
			}
		})
		// The user asked for one review and submitted the other, and a new policy ends both.
		t.Run("the end of an account and the end of its reviews", func(t *testing.T) {
			for _, deletionFirst := range []bool{false, true} {
				slug := fmt.Sprintf("reviews-%t-%d", deletionFirst, round)
				g := a.newGate(t, slug, "REV")
				askerID, asker := g.member(t, slug+"-asker", g.roles(t)["Member"])
				submitted, asked := g.newItem(t, g.list.ID, "Submitted", ""), g.newItem(t, g.list.ID, "Asked", "")
				first := g.asks(t, submitted)
				g.withdrawApproval(t, g.dev, submitted.ID, first.ID, 1, 200, "")
				g.resubmit(t, asker, submitted.ID, first.ID, 1, "", 201, "")
				second, _ := g.requestApproval(t, asker, asked.ID, `{"fromStatusId":"`+g.edge.FromStatusID+`","toStatusId":"`+g.edge.ToStatusID+`"}`, 201, "")
				end := request("DELETE", "users/"+askerID, "", a.token, 204)
				change := request("PUT", g.path("workflows/"+g.flow.ID+"/transitions/"+g.edge.ID+"/requirements"),
					`{"updatedAt":"`+written(g.flow.UpdatedAt)+`","requirements":[`+needsApproval([]string{reviewStep(1, g.adaID)})+`]}`, g.owner, 200)
				if deletionFirst {
					meet(t, "approval_requests", second.ID, end, change)
				} else {
					meet(t, "approval_requests", second.ID, change, end)
				}
				g.requireReview(t, submitted.ID, first.ID, "2 invalidated: closed, closed")
				g.requireReview(t, asked.ID, second.ID, "1 invalidated: closed, closed")
			}
		})
		// The user owns the cycle and chose its work items.
		t.Run("the end of an account and a change of its cycle", func(t *testing.T) {
			s := a.newTeam(t, fmt.Sprintf("cycle-host-%d", round))
			w := s.delivery(t, "Delivery")
			for i, c := range []struct {
				method, rest, body string
				status             int
			}{{"PATCH", "", `"name":"Renamed"`, 200}, {"POST", "/start", "", 200}, {"POST", "/close", "", 200}, {"DELETE", "", "", 204}} {
				for j, deletionFirst := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s%s, deletion first %t", c.method, c.rest, deletionFirst), func(t *testing.T) {
						authorID, author := s.member(t, fmt.Sprintf("cycle-author-%d-%d-%d", i, j, round), s.roles(t)["Admin"])
						l := s.itemsIn(t, fmt.Sprintf("CYC%d%d", i, j), w)
						planned, _ := s.cycle(t, author, l.project.ID, "January", "2027-01-01", "2027-01-31", "", 201, "")
						s.commit(t, author, l.project.ID, planned, itemIDs(s.newItem(t, l.list.ID, "One", ""), s.newItem(t, l.list.ID, "Two", "")), 200, "")
						if c.rest == "/close" {
							s.startCycle(t, s.owner, l.project.ID, planned.ID, 200, "")
						}
						body := c.body
						if body != "" {
							body = `{"updatedAt":"` + written(planned.UpdatedAt) + `",` + body + `}`
						}
						end, change := request("DELETE", "users/"+authorID, "", a.token, 204), request(c.method, s.cyclePath(l.project.ID, "/"+planned.ID+c.rest), body, s.owner, c.status)
						if deletionFirst {
							meet(t, "cycles", planned.ID, end, change)
						} else {
							meet(t, "cycles", planned.ID, change, end)
						}
					})
				}
			}
		})
		// The user is in no other place of the project, so only this one makes a change wait for them.
		t.Run("the end of an account that only a cycle or module names", func(t *testing.T) {
			s := a.newWorkplace(t, fmt.Sprintf("named-host-%d", round), "NAMED")
			p := s.project.ID
			s.allowParallel(t, s.owner, p, true, 200, "")
			for i, c := range []struct {
				name string
				// add returns the path of what names the user, and its revision.
				add func(id string) (path string, updatedAt time.Time)
			}{
				{"owner", func(id string) (string, time.Time) {
					c, _ := s.cycle(t, s.owner, p, "Cycle", "2027-01-01", "2027-01-31", `"ownerId":"`+id+`"`, 201, "")
					return s.cyclePath(p, "/"+c.ID), c.UpdatedAt
				}},
				{"lead", func(id string) (string, time.Time) {
					m, _ := s.module(t, s.owner, p, "Module", `"leadId":"`+id+`"`, 201, "")
					return s.modulePath(p, "/"+m.ID), m.UpdatedAt
				}},
				{"member", func(id string) (string, time.Time) {
					m, _ := s.module(t, s.owner, p, "Module", `"leadId":"","memberIds":["`+id+`"]`, 201, "")
					return s.modulePath(p, "/"+m.ID), m.UpdatedAt
				}},
			} {
				for _, deletionFirst := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s, deletion first %t", c.name, deletionFirst), func(t *testing.T) {
						id, _ := s.member(t, fmt.Sprintf("named-%d-%t-%d", i, deletionFirst, round), s.roles(t)["Member"])
						path, updatedAt := c.add(id)
						end, change := request("DELETE", "users/"+id, "", a.token, 204), request("PATCH", path, `{"updatedAt":"`+written(updatedAt)+`","name":"Renamed"}`, s.owner, 200)
						if deletionFirst {
							meet(t, "users", id, end, change)
						} else {
							meet(t, "users", id, change, end)
						}
						b, _ := apiHTTP(t, a.base, "GET", path, "", s.owner, 200, "")
						if strings.Contains(string(b), id) || !strings.Contains(string(b), `"name":"Renamed"`) {
							t.Errorf("afterwards it is %s, want it renamed and without the user", b)
						}
					})
				}
			}
		})
		// The user owns shared and personal views in two lists and arranged them.
		t.Run("the end of an account and a change of its views", func(t *testing.T) {
			s := a.newWorkplace(t, fmt.Sprintf("tab-host-%d", round), "TABLOCK")
			for i, c := range []struct {
				name   string
				status int
				// change returns the request that needs the row of the view, which is in the folder.
				change func(folder node, v itemTab) (method, path, body string)
				// refused is the status once the owner is gone.
				refused int
			}{
				{"edit", 200, func(_ node, v itemTab) (method, path, body string) {
					return "PATCH", "work-item-views/" + v.ID, `{"updatedAt":"` + written(v.UpdatedAt) + `","name":"Renamed"}`
				}, 200},
				{"unshare", 200, func(_ node, v itemTab) (method, path, body string) {
					return "PATCH", "work-item-views/" + v.ID, `{"updatedAt":"` + written(v.UpdatedAt) + `","visibility":"personal"}`
				}, 400},
				{"delete", 204, func(_ node, v itemTab) (method, path, body string) {
					return "DELETE", "work-item-views/" + v.ID, ""
				}, 204},
				{"purge", 204, func(folder node, _ itemTab) (method, path, body string) {
					return "DELETE", "trash/" + s.discard(t, s.owner, "folder", folder.ID), ""
				}, 204},
			} {
				for j, deletionFirst := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s, deletion first %t", c.name, deletionFirst), func(t *testing.T) {
						authorID, author := s.member(t, fmt.Sprintf("tab-%s-%t-%d", c.name, deletionFirst, round), s.roles(t)["Member"])
						folder := s.folder(t, s.project, fmt.Sprintf("Folder %d%d", i, j), "")
						lists := []node{s.team.list(t, s.project, "First", folder.ID), s.team.list(t, s.project, "Second", folder.ID)}
						// A purge deletes the views of the first list first, and the end of the account the
						// oldest ones, which are in the second.
						views := map[string]itemTab{}
						for _, list := range []node{lists[1], lists[0]} {
							in := `"listId":"` + list.ID + `",`
							views[list.Name] = s.newTab(t, author, "Shared", in+shared)
							s.arrangeTabs(t, author, in, s.newTab(t, author, "Personal", in))
						}
						held := views["Second"]
						method, path, body := c.change(folder, held)
						end := request("DELETE", "users/"+authorID, "", a.token, 204)
						if deletionFirst {
							meet(t, "saved_views", held.ID, end, request(method, s.path(path), body, s.owner, c.refused))
						} else {
							meet(t, "saved_views", held.ID, request(method, s.path(path), body, s.owner, c.status), end)
						}
					})
				}
			}
		})
		// The user is the author of both parents and has nothing to do with the work item.
		t.Run("another parent, then the end of the author of both", func(t *testing.T) {
			s := a.newWorkplace(t, fmt.Sprintf("parent-host-%d", round), "NEST")
			authorID, author := s.member(t, fmt.Sprintf("parent-author-%d", round), s.roles(t)["Admin"])
			former, _ := s.addItem(t, author, s.list.ID, "Former", "", 201, "")
			next, _ := s.addItem(t, author, s.list.ID, "Next", "", 201, "")
			item := s.newItem(t, s.list.ID, "Nested", childOf(former.ID))
			// PostgreSQL stores Former after Next now, so the end of the account meets them in the
			// opposite order.
			a.state.PlaceWorkItem(t, former.ID, s.team.list(t, s.project, "Other", "").ID, former.StatusID)
			meet(t, "work_items", former.ID, request("PUT", s.path("work-items/"+item.ID+"/parent"), nesting(item, next.ID), s.owner, 200), request("DELETE", "users/"+authorID, "", a.token, 204))
			s.requireParent(t, s.owner, item.ID, shownParent(next))
		})
		// New work items name the user because of the project and the list.
		t.Run("the end of an account and a creation with its defaults", func(t *testing.T) {
			s := a.newTeam(t, fmt.Sprintf("default-host-%d", round))
			w := s.delivery(t, "Delivery")
			reviewer := s.field(t, "reviewer", "Reviewer", "user", "")
			for i, deletionFirst := range []bool{false, true} {
				id, _ := s.member(t, fmt.Sprintf("default-%t-%d", deletionFirst, round), s.roles(t)["Admin"])
				l := s.itemsIn(t, fmt.Sprintf("AUTO%d", i), w)
				s.patch(t, s.owner, l.project, `"defaultAssigneeId":"`+id+`"`, 200, "")
				s.enable(t, "lists/"+l.list.ID, activation(reviewer, true, false, `"`+id+`"`))
				end, create := request("DELETE", "users/"+id, "", a.token, 204), request("POST", s.path("work-items"), `{"listId":"`+l.list.ID+`","title":"Late"}`, s.owner, 201)
				if deletionFirst {
					meet(t, "projects", l.project.ID, end, create)
				} else {
					meet(t, "projects", l.project.ID, create, end)
				}
				if got := s.foundItems(t, s.owner, "listId="+l.list.ID); len(got) != 1 || len(got[0].Assignees) != 0 {
					t.Errorf("the list holds %+v, want one work item without the user", got)
				}
			}
		})
		// Only a custom field names the user, whose end has to wait for the change.
		t.Run("a change with a user in a custom field, then their end", func(t *testing.T) {
			s := a.newTeam(t, fmt.Sprintf("value-host-%d", round))
			reviewer, crew := s.field(t, "reviewer", "Reviewer", "user", ""), s.field(t, "crew", "Crew", "users", "")
			l := s.itemsIn(t, "VALUE", s.delivery(t, "Delivery"))
			defaultID, _ := s.member(t, fmt.Sprintf("value-default-%d", round), s.roles(t)["Member"])
			presentID, _ := s.member(t, fmt.Sprintf("value-present-%d", round), s.roles(t)["Member"])
			s.enable(t, "lists/"+l.list.ID, activation(crew, true, false, ""))
			item := s.newItem(t, l.list.ID, "Shared", setting("crew", `["`+presentID+`"]`))
			s.enable(t, "lists/"+l.list.ID, activation(crew, true, false, ""), activation(reviewer, true, false, `"`+defaultID+`"`))
			meet(t, "projects", l.project.ID, request("POST", s.path("work-items"), `{"listId":"`+l.list.ID+`","title":"Late"}`, s.owner, 201), request("DELETE", "users/"+defaultID, "", a.token, 204))
			meet(t, "work_items", item.ID, request("PATCH", s.path("work-items/"+item.ID), `{"updatedAt":"`+written(item.UpdatedAt)+`",`+setting("crew", `["`+presentID+`","`+s.w.OwnerID+`"]`)+`}`, s.owner, 200),
				request("DELETE", "users/"+presentID, "", a.token, 204))
			s.requireValues(t, s.owner, item.ID, map[string]string{"crew": `["` + s.w.OwnerID + `"]`, "reviewer": "null"})
		})
		// The user is the author of the workflow and of the project and list that choose it.
		t.Run("the end of an account and a change around its workflow", func(t *testing.T) {
			s := a.newTeam(t, fmt.Sprintf("designing-host-%d", round))
			for i, c := range []struct {
				name   string
				status int
				// change returns the request that needs the row of the workflow.
				change func(w workflow, p project, list node) (method, path, body string)
			}{
				{"rename", 200, func(w workflow, _ project, _ node) (method, path, body string) {
					return "PATCH", "workflows/" + w.ID, `{"updatedAt":"` + written(w.UpdatedAt) + `","name":"` + w.Name + ` again"}`
				}},
				{"status", 200, func(w workflow, _ project, _ node) (method, path, body string) {
					return "PATCH", "workflows/" + w.ID + "/statuses/" + w.Statuses[0].ID, `{"updatedAt":"` + written(w.UpdatedAt) + `","name":"Closed"}`
				}},
				{"retirement", 200, func(w workflow, _ project, _ node) (method, path, body string) {
					return "POST", "workflows/" + w.ID + "/retirement", `{"updatedAt":"` + written(w.UpdatedAt) + `","impactRevision":"` +
						s.foresee(t, s.owner, w, "Open").ImpactRevision + `","statuses":[` + replacing(w.Statuses[0].ID, "") + `]}`
				}},
				{"delete", 204, func(w workflow, _ project, _ node) (method, path, body string) {
					return "DELETE", "workflows/" + w.ID, ""
				}},
				{"default", 200, func(w workflow, p project, _ node) (method, path, body string) {
					return "PATCH", "projects/" + p.ID, `{"updatedAt":"` + written(p.UpdatedAt) + `",` + selects(w.ID) + `}`
				}},
				{"override", 200, func(w workflow, _ project, list node) (method, path, body string) {
					return "PATCH", "lists/" + list.ID, `{"updatedAt":"` + written(list.UpdatedAt) + `",` + selects(w.ID) + `}`
				}},
			} {
				for j, deletionFirst := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s, deletion first %t", c.name, deletionFirst), func(t *testing.T) {
						authorID, author := s.member(t, fmt.Sprintf("designed-%s-%t-%d", c.name, deletionFirst, round), s.roles(t)["Admin"])
						w, _ := s.design(t, author, fmt.Sprintf(`{"name":"%s %d","statuses":[%s]}`, c.name, j, newStatus("Open", "#3e63dd", s.categories(t)[0].ID)), 201, "")
						p, _ := s.project(t, author, fmt.Sprintf("FLOW%d%d", i, j), "", 201, "")
						list, _ := s.add(t, author, "list", p.ID, "List", "", 201, "")
						method, path, body := c.change(w, p, list)
						end, change := request("DELETE", "users/"+authorID, "", a.token, 204), request(method, s.path(path), body, s.owner, c.status)
						if deletionFirst {
							meet(t, "workflows", w.ID, end, change)
						} else {
							meet(t, "workflows", w.ID, change, end)
						}
					})
				}
			}
		})
		t.Run("a new holder, then a first grant", func(t *testing.T) {
			name := fmt.Sprintf("joining%d", round)
			b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"`+name+`","permissions":[]}`, a.token, 201, "")
			role := decoded[account](t, b).ID
			meet(t, "roles", role,
				request("POST", "users", `{"email":"`+name+`@people.test","name":"`+name+`","password":"`+managedPassword+`","roleIds":["`+role+`"]}`, a.token, 201),
				request("PATCH", "roles/"+role, `{"permissions":["users:read"]}`, a.token, 200))
			b, _ = apiHTTP(t, a.base, "GET", "users?search="+name+"%40", "", a.token, 200, "")
			if got, want := decoded[struct{ Items []account }](t, b).Items[0].held(), "administrator["+name+"] staff[]"; got != want {
				t.Errorf("user holds %s, want %s", got, want)
			}
		})
	}
}
