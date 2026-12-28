package mail_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// newsroom is a workspace whose owner causes the notifications of others.
type newsroom struct {
	*suite
	base, owner, id, slug, workflow string
	member                          string
}

// colleague is a member of a newsroom.
type colleague struct{ id, addr, token string }

// ask sends a request as the owner of token and decodes the reply into out.
func (n newsroom) ask(t *testing.T, token, method, path, body string, status int, out any) {
	t.Helper()
	do(t, method, n.base+"/workspaces/"+n.id+path, body, token, status, "", out)
}

func (n newsroom) create(t *testing.T, path, body string) string {
	t.Helper()
	var created struct{ ID string }
	n.ask(t, n.owner, "POST", path, body, 201, &created)
	return created.ID
}

// signUp registers an account with the name and signs in.
func (s *suite) signUp(t *testing.T, base, name string) colleague {
	t.Helper()
	c := colleague{addr: newAddress()}
	call(t, "POST", base+"/auth/register", `{"email":"`+c.addr+`","password":"`+accountPassword+`","name":"`+name+`"}`, 201, "", nil)
	var session login
	call(t, "POST", base+"/auth/login", `{"email":"`+c.addr+`","password":"`+accountPassword+`"}`, 200, "", &session)
	c.token = session.AccessToken
	account, _ := s.state.User(t, c.addr)
	c.id = account.ID
	return c
}

func (s *suite) newNewsroom(t *testing.T, base, name, slug string) newsroom {
	t.Helper()
	owner := s.signUp(t, base, "Olive")
	var admin login
	call(t, "POST", base+"/auth/login", `{"email":"admin@acme.internal","password":"test-admin-secret"}`, 200, "", &admin)
	n := newsroom{suite: s, base: base, owner: owner.token, slug: slug}
	var created struct{ ID string }
	do(t, "POST", base+"/workspaces", `{"name":"`+name+`","slug":"`+slug+`","ownerEmail":"`+owner.addr+`"}`, admin.AccessToken, 201, "", &created)
	n.id = created.ID
	var categories []struct{ ID string }
	n.ask(t, n.owner, "GET", "/status-categories", "", 200, &categories)
	n.workflow = n.create(t, "/workflows", `{"name":"Delivery","statuses":[{"name":"Pending","color":"#8b8d98","categoryId":"`+categories[1].ID+`"}]}`)
	var roles struct{ Items []struct{ ID, Name string } }
	n.ask(t, n.owner, "GET", "/roles", "", 200, &roles)
	n.member = roles.Items[slices.IndexFunc(roles.Items, func(r struct{ ID, Name string }) bool { return r.Name == "Member" })].ID
	return n
}

// project creates a project and returns its ID with that of a list in it.
func (n newsroom) project(t *testing.T, identifier string) (id, list string) {
	t.Helper()
	id = n.create(t, "/projects", `{"name":"`+identifier+`","identifier":"`+identifier+`","workflowId":"`+n.workflow+`"}`)
	return id, n.create(t, "/projects/"+id+"/lists", `{"name":"List"}`)
}

// join makes somebody a member with access to the projects.
func (n newsroom) join(t *testing.T, name string, projects ...string) colleague {
	t.Helper()
	c := n.signUp(t, n.base, name)
	n.state.AddMember(t, n.id, c.id)
	for _, id := range projects {
		n.ask(t, n.owner, "PUT", "/scopes/"+id+"/assignments/"+c.id, `{"roleIds":["`+n.member+`"],"expectedRoleIds":[]}`, 200, nil)
	}
	return c
}

func (n newsroom) comment(t *testing.T, item, body string) string {
	t.Helper()
	return n.create(t, "/work-items/"+item+"/comments", `{"body":"`+body+`"}`)
}

func mention(c colleague) string { return "[@You](mention:" + c.id + ")" }

// settle waits until every event so far was handled.
func (n newsroom) settle(t *testing.T) {
	t.Helper()
	support.Poll(t, deliveryLimit, "the delivery of all events", func() bool { return n.state.UnfinishedEvents(t) == 0 })
}

// requireText requires the plain text of a mail.
func requireText(t *testing.T, m message, subject, want string) {
	t.Helper()
	if got := strings.TrimSpace(strings.ReplaceAll(m.Text, "\r\n", "\n")); m.Subject != subject || got != want {
		t.Errorf("the mail %q has\n%s\nwant %q with\n%s", m.Subject, got, subject, want)
	}
}

// testNotificationMail follows notifications out of the application: at once and in a digest.
func testNotificationMail(t *testing.T, s *suite) {
	api := start(t, s.binary, "api", "EMAIL_VERIFICATION_ENABLED=false")
	api.waitHealthy(t)
	worker := start(t, s.binary, "worker", "NOTIFICATION_INTERVAL=1s")
	n := s.newNewsroom(t, "http://"+api.addr+"/api/v1", "Acme & Co", "acme")
	atlas, atlasList := n.project(t, "ATL")
	borealis, borealisList := n.project(t, "BOR")

	t.Run("at once", func(t *testing.T) {
		ada := n.join(t, "Ada <Lovelace>", atlas)
		item := n.create(t, "/work-items", `{"listId":"`+atlasList+`","title":"Ship <it>"}`)
		var settings struct{ Channels struct{ Email, Push bool } }
		n.ask(t, ada.token, "PATCH", "/notification-settings", `{"events":[{"event":"mentions","inbox":true,"email":"immediate","push":"off"}]}`, 200, &settings)
		if !settings.Channels.Email || settings.Channels.Push {
			t.Errorf("the channels are %+v, want only mail", settings.Channels)
		}
		c := n.comment(t, item, "secret words "+mention(ada))
		n.comment(t, item, "no mention")
		n.settle(t)
		link := webAppURL + "/acme/work-items/ATL-1?comment=" + c
		mails := s.waitMailTo(t, ada.addr, 1)
		requireText(t, mails[0], "ATL-1 Ship <it>", "Hello Ada <Lovelace>,\n\nOlive mentioned you: ATL-1 Ship <it>\n\n"+link+"\n\nYou chose these emails in the notification settings of Acme & Co.")
		if want := `<p>Olive mentioned you: <a href="` + link + `">ATL-1 Ship &lt;it&gt;</a></p>`; !strings.Contains(mails[0].HTML, want) || strings.Contains(mails[0].HTML, "secret") {
			t.Errorf("the HTML is\n%s\nwant %s and no words of the comment", mails[0].HTML, want)
		}

		do(t, "PATCH", n.base+"/auth/me/preferences", `{"language":"id"}`, ada.token, 200, "", nil)
		// Without access at the moment of sending nothing leaves.
		s.state.DelayEvents(t, "notification.mail")
		c = n.comment(t, item, mention(ada))
		n.settle(t)
		kept := s.state.LatestEventOf(t, "notification.mail")
		s.due(t, kept)
		s.waitDelivered(t, kept)
		link = webAppURL + "/acme/work-items/ATL-1?comment=" + c
		requireText(t, s.waitMail(t, kept, 1)[0], "ATL-1 Ship <it>", "Halo Ada <Lovelace>,\n\nOlive menyebut Anda: ATL-1 Ship <it>\n\n"+link+"\n\nAnda memilih email ini dalam pengaturan notifikasi Acme & Co.")
		n.comment(t, item, mention(ada))
		n.settle(t)
		lost := s.state.LatestEventOf(t, "notification.mail")
		n.ask(t, n.owner, "PUT", "/scopes/"+atlas+"/assignments/"+ada.id, `{"roleIds":[],"expectedRoleIds":["`+n.member+`"]}`, 200, nil)
		s.due(t, lost)
		s.waitState(t, lost, "expired")
		s.waitMailTo(t, ada.addr, 2)
	})

	t.Run("a daily digest", func(t *testing.T) {
		const daily = `{"events":[{"event":"mentions","inbox":true,"email":"daily","push":"off"},{"event":"assignments","inbox":true,"email":"daily","push":"off"}]}`
		grace, bob := n.join(t, "Grace", atlas, borealis), n.join(t, "Bob", atlas)
		n.ask(t, grace.token, "PATCH", "/notification-settings", daily, 200, nil)
		first := n.create(t, "/work-items", `{"listId":"`+atlasList+`","title":"First","assignees":["`+grace.id+`"],"primaryAssigneeId":"`+grace.id+`"}`)
		n.settle(t)
		n.comment(t, first, mention(grace))
		second := n.create(t, "/work-items", `{"listId":"`+atlasList+`","title":"Read already"}`)
		n.comment(t, second, mention(grace))
		third := n.create(t, "/work-items", `{"listId":"`+atlasList+`","title":"Archived"}`)
		n.comment(t, third, mention(grace))
		hidden := n.create(t, "/work-items", `{"listId":"`+borealisList+`","title":"Hidden plan"}`)
		n.comment(t, hidden, mention(grace))
		n.settle(t)

		s.state.DelayEvents(t, "notification.digest")
		s.state.AgeNotifications(t, grace.id)
		support.Poll(t, deliveryLimit, "the digest", func() bool { return s.state.CountEvents(t, "notification.digest") == 1 })
		digest := s.state.LatestEventOf(t, "notification.digest")
		// Between the digest and its mail Grace deals with two of the work items and loses one.
		var inbox struct {
			Items []struct {
				Notifications []struct {
					ID   string
					Item struct{ ID string }
				}
			}
		}
		n.ask(t, grace.token, "GET", "/inbox", "", 200, &inbox)
		for _, e := range inbox.Items {
			for _, found := range e.Notifications {
				change := map[string]any{"notificationIds": []string{found.ID}}
				switch found.Item.ID {
				case second:
					change["isRead"] = true
				case third:
					change["isArchived"] = true
				default:
					continue
				}
				body, err := json.Marshal(change)
				if err != nil {
					t.Fatal(err)
				}
				n.ask(t, grace.token, "PATCH", "/inbox", string(body), 200, nil)
			}
		}
		n.ask(t, n.owner, "PUT", "/scopes/"+borealis+"/assignments/"+grace.id, `{"roleIds":[],"expectedRoleIds":["`+n.member+`"]}`, 200, nil)
		// The worker dies while the mail server does not answer, and another one repeats it.
		resume := pause(t, s.mailpit.container)
		s.due(t, digest)
		s.waitState(t, digest, "processing")
		worker.kill(t)
		resume()
		s.state.ExpireClaim(t, digest)
		start(t, s.binary, "worker", "NOTIFICATION_INTERVAL=1s")
		s.waitDelivered(t, digest)
		requireText(t, s.waitMailTo(t, grace.addr, 1)[0], "Daily digest of Acme & Co", "Hello Grace,\n\nThis is unread in your inbox of Acme & Co:\n\nATL-2 First\n"+webAppURL+"/acme/work-items/ATL-2\n"+
			"- Olive mentioned you\n- Olive assigned this work item to you\n\nOpen your inbox: "+webAppURL+"/acme/inbox\n\nYou chose this digest in the notification settings of Acme & Co.")

		// The day has its digest. That of Bob proves that a round passed.
		n.ask(t, bob.token, "PATCH", "/notification-settings", daily, 200, nil)
		n.comment(t, first, mention(grace)+" "+mention(bob))
		n.settle(t)
		s.state.AgeNotifications(t, grace.id)
		s.state.AgeNotifications(t, bob.id)
		support.Poll(t, deliveryLimit, "the digest of Bob", func() bool { return s.state.CountEvents(t, "notification.digest") == 2 })
		empty := s.state.LatestEventOf(t, "notification.digest")
		n.ask(t, bob.token, "POST", "/inbox/read-all", `{"until":"`+time.Now().Add(time.Hour).UTC().Format(time.RFC3339)+`"}`, 200, nil)
		s.due(t, empty)
		s.waitState(t, empty, "expired")
		s.waitMailTo(t, bob.addr, 0)

		// The next one has only what came since.
		s.state.AgeDigests(t, grace.id)
		support.Poll(t, deliveryLimit, "the next digest", func() bool { return s.state.CountEvents(t, "notification.digest") == 3 })
		next := s.state.LatestEventOf(t, "notification.digest")
		s.due(t, next)
		s.waitDelivered(t, next)
		requireText(t, s.waitMail(t, next, 1)[0], "Daily digest of Acme & Co", "Hello Grace,\n\nThis is unread in your inbox of Acme & Co:\n\nATL-2 First\n"+webAppURL+"/acme/work-items/ATL-2\n"+
			"- Olive mentioned you\n\nOpen your inbox: "+webAppURL+"/acme/inbox\n\nYou chose this digest in the notification settings of Acme & Co.")
		s.waitMailTo(t, grace.addr, 2)
	})
}
