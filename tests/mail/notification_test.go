package mail_test

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// newsroom is a workspace whose owner causes the notifications of others.
type newsroom struct {
	*suite
	base, owner, id, slug, workflow string
	// lead and member are the roles of the owner and of everybody else.
	lead, member string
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
	n.workflow = n.create(t, "/workflows", `{"name":"Delivery","statuses":[{"name":"Pending","color":"#8b8d98","categoryId":"`+categories[1].ID+`"},{"name":"Done","color":"#30a46c","categoryId":"`+categories[3].ID+`"}]}`)
	var roles struct{ Items []struct{ ID, Name string } }
	n.ask(t, n.owner, "GET", "/roles", "", 200, &roles)
	for _, r := range roles.Items {
		switch r.Name {
		case "Owner":
			n.lead = r.ID
		case "Member":
			n.member = r.ID
		}
	}
	return n
}

// finishing lets the owner finish work items and returns that change as JSON members.
func (n newsroom) finishing(t *testing.T) string {
	t.Helper()
	var flow struct {
		UpdatedAt   string
		Statuses    []struct{ ID string }
		Transitions []struct{ ID string }
	}
	n.ask(t, n.owner, "GET", "/workflows/"+n.workflow, "", 200, &flow)
	n.ask(t, n.owner, "POST", "/workflows/"+n.workflow+"/transitions", `{"updatedAt":"`+flow.UpdatedAt+`","fromStatusId":"`+flow.Statuses[0].ID+`","toStatusId":"`+flow.Statuses[1].ID+`"}`, 200, &flow)
	n.ask(t, n.owner, "PUT", "/workflows/"+n.workflow+"/grants", `{"changes":[{"roleId":"`+n.lead+`","transitionId":"`+flow.Transitions[0].ID+`","conditions":["ALL"],"expectedConditions":[]}]}`, 200, nil)
	return `"expectedStatusId":"` + flow.Statuses[0].ID + `","statusId":"` + flow.Statuses[1].ID + `"`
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

	t.Run("installation policy", func(t *testing.T) {
		var admin login
		call(t, "POST", n.base+"/auth/login", `{"email":"admin@acme.internal","password":"test-admin-secret"}`, 200, "", &admin)
		url := n.base + "/settings/general"
		const defaults = `{"emailNotifications":true,"pushNotifications":true,"trashDays":30,"versionDays":90}`
		const limited = `{"emailNotifications":false,"pushNotifications":false,"trashDays":14,"versionDays":45}`
		do(t, "GET", url, "", n.owner, 403, "AUTH_FORBIDDEN", nil)
		do(t, "PUT", url, limited, n.owner, 403, "AUTH_FORBIDDEN", nil)
		do(t, "GET", url, "", admin.AccessToken, 200, "", nil)
		project, list := n.project(t, "POL")
		person := n.join(t, "Lin", project)
		n.ask(t, person.token, "PATCH", "/notification-settings", `{"events":[{"event":"mentions","inbox":true,"email":"immediate","push":"off"}]}`, 200, nil)
		s.state.DelayEvents(t, "notification.mail")
		item := n.create(t, "/work-items", `{"listId":"`+list+`","title":"Policy"}`)
		n.comment(t, item, mention(person))
		n.settle(t)
		event := s.state.LatestEventOf(t, "notification.mail")
		defer do(t, "PUT", url, defaults, admin.AccessToken, 200, "", nil)
		do(t, "PUT", url, limited, admin.AccessToken, 200, "", nil)
		do(t, "PUT", url, `{"emailNotifications":true,"pushNotifications":true,"trashDays":0,"versionDays":91}`, admin.AccessToken, 400, "VALIDATION_FAILED", nil)
		var channels struct{ Channels struct{ Email bool } }
		n.ask(t, person.token, "GET", "/notification-settings", "", 200, &channels)
		if channels.Channels.Email {
			t.Error("email still offered")
		}
		s.due(t, event)
		s.waitState(t, event, "expired")
		s.waitMailTo(t, person.addr, 0)
		next := s.newNewsroom(t, n.base, "Policy", "new-policy")
		var days struct{ RetentionDays int }
		next.ask(t, next.owner, "GET", "/trash-settings", "", 200, &days)
		if days.RetentionDays != 14 {
			t.Errorf("trash retained %d days", days.RetentionDays)
		}
		next.ask(t, next.owner, "GET", "/page-version-settings", "", 200, &days)
		if days.RetentionDays != 45 {
			t.Errorf("versions retained %d days", days.RetentionDays)
		}
		n.ask(t, n.owner, "GET", "/trash-settings", "", 200, &days)
		if days.RetentionDays != 30 {
			t.Errorf("existing trash changed to %d days", days.RetentionDays)
		}
	})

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
		s.state.AgeNotifications(t, grace.id, 24*time.Hour)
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
		s.state.AgeNotifications(t, grace.id, 24*time.Hour)
		s.state.AgeNotifications(t, bob.id, 24*time.Hour)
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

	t.Run("every event at once", func(t *testing.T) { testMailedEvents(t, s, n, atlas, atlasList) })
	t.Run("a digest and quiet hours", func(t *testing.T) { testQuietDigest(t, s, n, atlas, atlasList) })
	t.Run("a page", func(t *testing.T) { testPageMail(t, s, n, atlas) })
}

// testPageMail tells of comments on a page at once and in a digest, as long as it can be opened.
func testPageMail(t *testing.T, s *suite, n newsroom, project string) {
	start(t, s.binary, "worker", "NOTIFICATION_INTERVAL=1s")
	hugo, ida := n.join(t, "Hugo", project), n.join(t, "Ida", project)
	for who, pace := range map[string]string{hugo.token: "immediate", ida.token: "daily"} {
		n.ask(t, who, "PATCH", "/notification-settings", `{"events":[{"event":"mentions","inbox":true,"email":"`+pace+`","push":"off"}]}`, 200, nil)
	}
	page := n.create(t, "/pages", `{"title":"Launch <plan>","parentKind":"project","parentId":"`+project+`"}`)
	comment := n.create(t, "/pages/"+page+"/comments", `{"body":"secret `+mention(hugo)+` `+mention(ida)+`"}`)
	n.settle(t)
	link := webAppURL + "/acme/pages/" + page
	requireText(t, s.waitMailTo(t, hugo.addr, 1)[0], "Launch <plan>", "Hello Hugo,\n\nOlive mentioned you: Launch <plan>\n\n"+link+"?comment="+comment+
		"\n\nYou chose these emails in the notification settings of Acme & Co.")

	s.state.DelayEvents(t, "notification.digest")
	digests := s.state.CountEvents(t, "notification.digest")
	digest := func() string {
		t.Helper()
		s.state.AgeNotifications(t, ida.id, 24*time.Hour)
		digests++
		support.Poll(t, deliveryLimit, "the digest", func() bool { return s.state.CountEvents(t, "notification.digest") == digests })
		return s.state.LatestEventOf(t, "notification.digest")
	}
	first := digest()
	s.due(t, first)
	s.waitDelivered(t, first)
	requireText(t, s.waitMailTo(t, ida.addr, 1)[0], "Daily digest of Acme & Co", "Hello Ida,\n\nThis is unread in your inbox of Acme & Co:\n\nLaunch <plan>\n"+link+"\n"+
		"- Olive mentioned you\n\nOpen your inbox: "+webAppURL+"/acme/inbox\n\nYou chose this digest in the notification settings of Acme & Co.")

	// A digest of a page that became private meanwhile does not leave.
	n.create(t, "/pages/"+page+"/comments", `{"body":"`+mention(ida)+`"}`)
	n.settle(t)
	s.state.AgeDigests(t, ida.id)
	second := digest()
	var shared struct{ UpdatedAt string }
	n.ask(t, n.owner, "GET", "/pages/"+page, "", 200, &shared)
	n.ask(t, n.owner, "PUT", "/pages/"+page+"/sharing", `{"updatedAt":"`+shared.UpdatedAt+`","visibility":"private","people":[]}`, 200, nil)
	s.due(t, second)
	s.waitState(t, second, "expired")
	s.waitMailTo(t, ida.addr, 1)
}

// testMailedEvents has a mail at once for each group of events but mentions, and holds one in the
// quiet hours.
func testMailedEvents(t *testing.T, s *suite, n newsroom, project, list string) {
	start(t, s.binary, "worker", "NOTIFICATION_INTERVAL=1s")
	eve := n.join(t, "Eve", project)
	events := make([]string, 0, 6)
	for _, event := range []string{"assignments", "replies", "status_changes", "due_dates", "approvals", "followed_items"} {
		events = append(events, `{"event":"`+event+`","inbox":true,"email":"immediate","push":"off"}`)
	}
	n.ask(t, eve.token, "PATCH", "/notification-settings", `{"events":[`+strings.Join(events, ",")+`]}`, 200, nil)
	// revise changes the work item as the owner.
	revise := func(item, changes string) {
		t.Helper()
		var current struct{ UpdatedAt string }
		n.ask(t, n.owner, "GET", "/work-items/"+item, "", 200, &current)
		n.ask(t, n.owner, "PATCH", "/work-items/"+item, `{"updatedAt":"`+current.UpdatedAt+`",`+changes+`}`, 200, nil)
		n.settle(t)
	}
	var mails int
	// requireMail requires one more mail, which says what happened.
	requireMail := func(item, want string) {
		t.Helper()
		mails++
		all := s.waitMailTo(t, eve.addr, mails)
		if !slices.ContainsFunc(all, func(m message) bool {
			return strings.HasPrefix(m.Subject, item) && strings.Contains(m.Text, want+": "+item)
		}) {
			t.Errorf("no mail about %s says %q", item, want)
		}
	}
	item := n.create(t, "/work-items", `{"listId":"`+list+`","title":"Launch","assignees":["`+eve.id+`"],"primaryAssigneeId":"`+eve.id+`"}`)
	var created struct{ Key string }
	n.ask(t, n.owner, "GET", "/work-items/"+item, "", 200, &created)
	n.settle(t)
	requireMail(created.Key, "Olive assigned this work item to you")
	var thread struct{ ID string }
	n.ask(t, eve.token, "POST", "/work-items/"+item+"/comments", `{"body":"When?"}`, 201, &thread)
	n.settle(t)
	n.create(t, "/work-items/"+item+"/comments", `{"body":"Monday","threadId":"`+thread.ID+`"}`)
	n.settle(t)
	requireMail(created.Key, "Olive replied in a thread")
	revise(item, `"title":"Launch it"`)
	requireMail(created.Key, "Olive changed this work item")
	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	revise(item, `"dueDate":"`+tomorrow.Format(time.DateOnly)+`"`)
	mails++ // The date itself is a change of the work item as well.
	requireMail(created.Key, "Due on "+tomorrow.Format("2 January 2006"))
	revise(item, `"dueDate":""`)
	requireMail(created.Key, "Olive changed this work item")
	finishing := n.finishing(t)
	requestReview := func(token, reviewers string) (id string) {
		t.Helper()
		var request struct{ ID string }
		statuses := strings.NewReplacer("expectedStatusId", "fromStatusId", "statusId", "toStatusId").Replace(finishing)
		n.ask(t, token, "POST", "/work-items/"+item+"/approval-requests", `{`+statuses+`,"steps":[{"threshold":1,`+reviewers+`}]}`, 201, &request)
		n.settle(t)
		return request.ID
	}
	decide := func(token, request, decision string) {
		t.Helper()
		n.ask(t, token, "POST", "/work-items/"+item+"/approval-requests/"+request+"/decisions", `{"submission":1,"step":0,`+decision+`}`, 201, nil)
		n.settle(t)
	}
	asked := requestReview(n.owner, `"userIds":["`+eve.id+`"]`)
	requireMail(created.Key, "Olive asks for your review")
	link := webAppURL + "/acme/work-items/" + created.Key + "?approval=" + asked
	if all := s.waitMailTo(t, eve.addr, mails); !slices.ContainsFunc(all, func(m message) bool { return strings.Contains(m.Text, link) }) {
		t.Errorf("no mail leads to %s", link)
	}
	decide(eve.token, asked, `"decision":"approved"`)
	for want, decision := range map[string]string{"Olive rejected your request for approval": `"decision":"rejected","reason":"Secret reason"`, "Olive gave the last approval": `"decision":"approved"`} {
		decide(n.owner, requestReview(eve.token, `"roleIds":["`+n.lead+`"]`), decision)
		requireMail(created.Key, want)
	}
	for _, m := range s.waitMailTo(t, eve.addr, mails) {
		if strings.Contains(m.Text, "Secret reason") {
			t.Errorf("the mail quotes the reason: %s", m.Text)
		}
	}
	requiring := func(requirements string) {
		t.Helper()
		var flow struct {
			UpdatedAt   string
			Transitions []struct{ ID string }
		}
		n.ask(t, n.owner, "GET", "/workflows/"+n.workflow, "", 200, &flow)
		n.ask(t, n.owner, "PUT", "/workflows/"+n.workflow+"/transitions/"+flow.Transitions[0].ID+"/requirements", `{"updatedAt":"`+flow.UpdatedAt+`","requirements":[`+requirements+`]}`, 200, nil)
	}
	requiring(`{"kind":"approval","approval":{"steps":[{"threshold":1,"userIds":["` + eve.id + `"]}],"materialFields":[{"kind":"field","key":"title"}]}}`)
	n.ask(t, n.owner, "POST", "/work-items/"+item+"/approval-requests", `{`+strings.NewReplacer("expectedStatusId", "fromStatusId", "statusId", "toStatusId").Replace(finishing)+`}`, 201, nil)
	n.settle(t)
	requireMail(created.Key, "Olive asks for your review")
	revise(item, `"title":"Launch it now"`)
	mails++ // The title itself is a change of the work item as well.
	requireMail(created.Key, "Olive made an approval invalid that you were part of")
	requiring("")
	revise(item, finishing)
	requireMail(created.Key, "Olive changed the status from Pending to Done")

	// In the quiet hours the mail waits until they are over.
	now := time.Now().UTC()
	until := now.Truncate(time.Minute).Add(3 * time.Hour)
	n.ask(t, eve.token, "PATCH", "/notification-settings", `{"timeZone":"UTC","quietHours":{"hours":{"from":"`+now.Add(-time.Hour).Format("15:04")+`","until":"`+until.Format("15:04")+`"}}}`, 200, nil)
	revise(item, `"title":"Launched"`)
	event := s.state.LatestEventOf(t, "notification.mail")
	if e, _ := s.state.OutboxEvent(t, event); e.State != "pending" || e.Attempts != 0 || !e.AvailableAt.Equal(until) {
		t.Errorf("the mail is %s after %d attempts and leaves at %v, want it held until %v", e.State, e.Attempts, e.AvailableAt.UTC(), until)
	}
	s.waitMailTo(t, eve.addr, mails)
	n.ask(t, eve.token, "PATCH", "/notification-settings", `{"quietHours":{}}`, 200, nil)
	s.due(t, event)
	s.waitDelivered(t, event)
	requireMail(created.Key, "Olive changed this work item")
}

// testQuietDigest has a digest whose hour is in quiet hours that pass midnight.
func testQuietDigest(t *testing.T, s *suite, n newsroom, project, list string) {
	start(t, s.binary, "worker", "NOTIFICATION_INTERVAL=1s")
	fay, marker := n.join(t, "Fay", project), n.join(t, "Gil", project)
	// The time zone in which it is about midnight.
	zone := "Etc/GMT"
	if h := time.Now().UTC().Hour(); h >= 12 {
		zone += "-" + strconv.Itoa(24-h) // It is ahead of UTC, whatever the sign suggests.
	} else if h > 0 {
		zone += "+" + strconv.Itoa(h)
	}
	const daily = `"events":[{"event":"mentions","inbox":true,"email":"daily","push":"off"}]`
	n.ask(t, fay.token, "PATCH", "/notification-settings", `{`+daily+`,"digestHour":23,"timeZone":"`+zone+`","quietHours":{"hours":{"from":"22:00","until":"03:00"}}}`, 200, nil)
	n.ask(t, marker.token, "PATCH", "/notification-settings", `{`+daily+`,"digestHour":0,"timeZone":"`+zone+`"}`, 200, nil)
	item := n.create(t, "/work-items", `{"listId":"`+list+`","title":"Overnight"}`)
	n.comment(t, item, mention(fay)+" "+mention(marker))
	n.settle(t)
	s.state.DelayEvents(t, "notification.digest")
	digests := s.state.CountEvents(t, "notification.digest")
	awaitDigest := func(what string) string {
		t.Helper()
		digests++
		support.Poll(t, deliveryLimit, what, func() bool { return s.state.CountEvents(t, "notification.digest") == digests })
		return s.state.LatestEventOf(t, "notification.digest")
	}
	// Both have news from between 22:00 and 23:00. That of Gil proves that a round passed.
	s.state.AgeNotifications(t, fay.id, 2*time.Hour)
	s.state.AgeNotifications(t, marker.id, 2*time.Hour)
	other := awaitDigest("the digest outside the quiet hours")
	s.due(t, other)
	s.waitDelivered(t, other)
	s.waitMailTo(t, marker.addr, 1)
	s.waitMailTo(t, fay.addr, 0)

	// Now they end at midnight, and with them the wait.
	n.ask(t, fay.token, "PATCH", "/notification-settings", `{"quietHours":{"hours":{"from":"22:00","until":"00:00"}}}`, 200, nil)
	digest := awaitDigest("the digest at the end of the quiet hours")
	// Quiet hours that began before the mail leaves hold it as well.
	n.ask(t, fay.token, "PATCH", "/notification-settings", `{"quietHours":{"hours":{"from":"22:00","until":"03:00"}}}`, 200, nil)
	s.due(t, digest)
	support.Poll(t, deliveryLimit, "the held digest", func() bool {
		e, _ := s.state.OutboxEvent(t, digest)
		return e.State == "pending" && e.AvailableAt.After(time.Now().Add(90*time.Minute))
	})
	s.waitMailTo(t, fay.addr, 0)
	n.ask(t, fay.token, "PATCH", "/notification-settings", `{"quietHours":{}}`, 200, nil)
	s.due(t, digest)
	s.waitDelivered(t, digest)
	s.waitMailTo(t, fay.addr, 1)
}
