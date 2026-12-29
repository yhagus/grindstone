package migration_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

func testNotificationSettings(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"MAIL_MODE=local", "SMTP_ADDR=", "NOTIFICATION_INTERVAL=1s"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("choices", func(t *testing.T) { testNotificationChoices(t, a) })
	t.Run("muted events", func(t *testing.T) { testMutedEvents(t, a) })
	t.Run("several reasons", func(t *testing.T) { testSeveralReasons(t, a) })
	t.Run("due dates without access", func(t *testing.T) { testUnreachedDueDates(t, a) })
	t.Run("due dates", func(t *testing.T) { testDueNotifications(t, a) })
	t.Run("time zones", func(t *testing.T) { testLocalDueDates(t, a) })
}

// settings changes the notification settings of the owner of token with body and returns the reply.
func (s team) settings(t *testing.T, token, body string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("notification-settings"), body, token, 200, "")
	return b
}

// chosen writes the choice for one group of events.
func chosen(event, inbox, email, push string) string {
	return `{"event":"` + event + `","inbox":` + inbox + `,"email":"` + email + `","push":"` + push + `"}`
}

var notificationEvents = []string{"assignments", "mentions", "replies", "status_changes", "due_dates", "approvals", "followed_items"}

// everyEvent writes the same choice for each group of events.
func everyEvent(inbox, email, push string) string {
	var list []string
	for _, event := range notificationEvents {
		list = append(list, chosen(event, inbox, email, push))
	}
	return "[" + strings.Join(list, ",") + "]"
}

func testNotificationChoices(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "choosing", "CHO")
	other, _ := s.team.project(t, s.owner, "ELS", selects(s.flow.ID), 201, "")
	guest := s.roles(t)["Guest"]
	ada, token := s.member(t, "choosing-ada")
	s.assign(t, s.project.ID, ada, guest)
	s.member(t, "choosing-bob", guest)
	bob := a.signIn(t, "choosing-bob").AccessToken
	requireSettings := func(token, want string) {
		t.Helper()
		b, _ := apiHTTP(t, s.base, "GET", s.path("notification-settings"), "", token, 200, "")
		if !sameJSON(t, b, want) {
			t.Errorf("the settings are %s, want %s", b, want)
		}
	}
	const local = `{"channels":{"email":false,"push":false},`
	defaults := everyEvent("true", "off", "off")
	requireSettings(token, local+`"events":`+defaults+`,"projects":[],"digestHour":8,"timeZone":"UTC"}`)

	mentions, replies := chosen("mentions", "true", "immediate", "off"), chosen("replies", "false", "daily", "immediate")
	events := strings.Replace(strings.Replace(defaults, chosen("mentions", "true", "off", "off"), mentions, 1), chosen("replies", "true", "off", "off"), replies, 1)
	want := `"events":` + events + `,"projects":[],"quietHours":{"from":"22:30","until":"07:00"},"digestHour":17,"timeZone":"Asia/Jakarta"}`
	if b := s.settings(t, token, `{"events":[`+mentions+`,`+replies+`],"quietHours":{"hours":{"from":"22:30","until":"07:00"}},"digestHour":17,"timeZone":"Asia/Jakarta"}`); !sameJSON(t, b, local+want) {
		t.Errorf("the change answers %s, want %s", b, want)
	}
	// Another change leaves the rest alone, and nobody else has any of it.
	s.settings(t, token, `{"digestHour":6,"quietHours":{}}`)
	requireSettings(token, local+`"events":`+events+`,"projects":[],"digestHour":6,"timeZone":"Asia/Jakarta"}`)
	requireSettings(bob, local+`"events":`+defaults+`,"projects":[],"digestHour":8,"timeZone":"UTC"}`)
	// The preference of the user comes before the device.
	apiHTTP(t, s.base, "PATCH", "auth/me/preferences", `{"timeZone":"Europe/Berlin"}`, token, 200, "")

	place := func(projectID string) string { return s.path("notification-settings/projects/" + projectID) }
	muted := chosen("status_changes", "false", "off", "off")
	b, _ := apiHTTP(t, s.base, "PUT", place(s.project.ID), `{"events":[`+muted+`,`+mentions+`]}`, token, 200, "")
	overridden := local + `"events":` + events + `,"projects":[{"projectId":"` + s.project.ID + `","name":"CHO","events":[` + mentions + `,` + muted + `]}],"digestHour":6,"timeZone":"Europe/Berlin"}`
	if !sameJSON(t, b, overridden) {
		t.Errorf("the choices for a project answer %s, want %s", b, overridden)
	}
	requireSettings(token, overridden)
	apiHTTP(t, s.base, "PUT", place(other.ID), `{"events":[]}`, token, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "PUT", place(unknownID), `{"events":[]}`, token, 404, "NOT_FOUND")
	// The choice stays while the project is out of reach, but nothing tells its name.
	s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{guest}, 200, "")
	requireSettings(token, local+`"events":`+events+`,"projects":[],"digestHour":6,"timeZone":"Europe/Berlin"}`)
	s.assign(t, s.project.ID, ada, guest)
	requireSettings(token, overridden)
	apiHTTP(t, s.base, "PUT", place(s.project.ID), `{"events":[]}`, token, 200, "")
	requireSettings(token, local+`"events":`+events+`,"projects":[],"digestHour":6,"timeZone":"Europe/Berlin"}`)

	for body, fields := range map[string][]string{
		`{"digestHour":24}`:        {"digestHour"},
		`{"timeZone":"Mars/Base"}`: {"timeZone"},
		`{"quietHours":{"hours":{"from":"7:00","until":"24:00"}}}`:        {"quietHours.hours.from", "quietHours.hours.until"},
		`{"quietHours":{"hours":{"from":"07:00","until":"07:00"}}}`:       {"quietHours.hours"},
		`{"events":[` + mentions + `,` + mentions + `]}`:                  {"events"},
		`{"events":[` + chosen("mentions", "true", "off", "daily") + `]}`: {"events.0.push"},
		`{"events":[` + chosen("reminders", "true", "off", "off") + `]}`:  {"events.0.event"},
		`{"events":[{"event":"mentions","email":"off","push":"off"}]}`:    {"events.0.inbox"},
	} {
		b, _ := apiHTTP(t, s.base, "PATCH", s.path("notification-settings"), body, token, 400, "VALIDATION_FAILED")
		requireFields(t, b, fields...)
	}
	s.create(t, "choosing-outsider")
	apiHTTP(t, s.base, "GET", s.path("notification-settings"), "", a.signIn(t, "choosing-outsider").AccessToken, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "PATCH", s.path("notification-settings"), `{"digestHour":6}`, a.signIn(t, "choosing-outsider").AccessToken, 404, "NOT_FOUND")
	// Without a key for push no browser can subscribe.
	apiHTTP(t, s.base, "PUT", "auth/push-subscription", `{"endpoint":"https://push.example/1","keys":{"p256dh":"x","auth":"x"}}`, token, 409, "PUSH_UNAVAILABLE")
}

// arrived returns the kind and the work item of every notification in the inbox, sorted.
func (s team) arrived(t *testing.T, token string) []string {
	t.Helper()
	list := []string{}
	for _, e := range s.inbox(t, token, "").Items {
		for _, n := range e.Notifications {
			list = append(list, n.Kind+" "+n.Item.Key)
		}
	}
	slices.Sort(list)
	return list
}

func (s team) requireArrived(t *testing.T, token string, want ...string) {
	t.Helper()
	if got := s.arrived(t, token); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the inbox has %q, want %q", got, want)
	}
}

// inDays returns the day that many days after today in UTC. A test that passes midnight still
// finds a due date of tomorrow approaching.
func inDays(n int) string { return time.Now().UTC().AddDate(0, 0, n).Format(time.DateOnly) }

func testMutedEvents(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "muting", "MUT")
	loud, _ := s.team.project(t, s.owner, "LOU", selects(s.flow.ID), 201, "")
	list := s.team.list(t, loud, "Loud", "")
	roles := s.roles(t)
	ada, adaToken := s.member(t, "muting-ada", roles["Member"])
	bob, bobToken := s.member(t, "muting-bob", roles["Member"])
	// Ada hears of nothing but what happens in the second project, and Bob of everything.
	s.settings(t, adaToken, `{"events":`+everyEvent("false", "off", "off")+`}`)
	apiHTTP(t, s.base, "PUT", s.path("notification-settings/projects/"+loud.ID), `{"events":`+everyEvent("true", "off", "off")+`}`, adaToken, 200, "")
	// This installation sends no mail, so the choice of it changes nothing.
	s.settings(t, bobToken, `{"events":`+everyEvent("true", "immediate", "immediate")+`}`)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	s.permit(t, s.owner, s.flow, []matrixChange{allow(roles["Owner"], edge)}, 200, "")

	due := inDays(1)
	var items []workItem
	for _, listID := range []string{s.list.ID, list.ID} {
		items = append(items, s.newItem(t, listID, "Ship", assignment("", ada, bob)+`,"dueDate":"`+due+`"`))
	}
	for _, i := range items {
		root := s.said(t, adaToken, i.ID, "", "Ready?")
		s.said(t, bobToken, i.ID, root.ID, "Soon")
		s.settle(t)
		s.said(t, s.owner, i.ID, root.ID, "Now")
		s.said(t, s.owner, i.ID, "", "[@Ada](mention:"+ada+") [@Bob](mention:"+bob+")")
		s.editItem(t, s.owner, s.readItem(t, s.owner, i.ID), `"title":"Shipping"`, 200, "")
	}
	s.settle(t)
	support.Poll(t, 30*time.Second, "both due dates in the inbox of Bob", func() bool {
		arrived := s.arrived(t, bobToken)
		return slices.Contains(arrived, "due MUT-1") && slices.Contains(arrived, "due LOU-1")
	})
	for _, i := range items {
		s.editItem(t, s.owner, s.readItem(t, s.owner, i.ID), moving(edge), 200, "")
	}
	s.settle(t)
	// The replies are Bob's and the owner's. Bob also got Ada's question as a follower.
	s.requireArrived(t, adaToken, "assigned_item LOU-1", "due LOU-1", "mention LOU-1", "reply LOU-1", "reply LOU-1", "status LOU-1", "subscribed LOU-1")
	s.requireArrived(t, bobToken, "assigned_item LOU-1", "assigned_item MUT-1", "due LOU-1", "due MUT-1", "mention LOU-1", "mention MUT-1", "reply LOU-1", "reply MUT-1",
		"status LOU-1", "status MUT-1", "subscribed LOU-1", "subscribed LOU-1", "subscribed MUT-1", "subscribed MUT-1")
	if n := a.state.CountEvents(t, "notification.mail"); n > 0 {
		t.Errorf("%d mails are on their way without a mail server", n)
	}

	// What came while the events were muted stays away, and an assignment of a comment is one too.
	s.settings(t, adaToken, `{"events":[`+chosen("assignments", "true", "off", "off")+`]}`)
	c := s.said(t, s.owner, items[0].ID, "", "Check")
	s.charge(t, s.owner, items[0].ID, c.ID, ada, 200, "")
	s.settle(t)
	s.requireArrived(t, adaToken, "assigned_comment MUT-1", "assigned_item LOU-1", "due LOU-1", "mention LOU-1", "reply LOU-1", "reply LOU-1", "status LOU-1", "subscribed LOU-1")
}

// testSeveralReasons has events that concern somebody in more than one way, of which they muted
// the most specific one.
func testSeveralReasons(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "reasoning", "WHY")
	member := s.roles(t)["Member"]
	muting := func(name, event string) (id, token string) {
		t.Helper()
		id, token = s.member(t, "reasoning-"+name, member)
		s.settings(t, token, `{"events":[`+chosen(event, "false", "off", "off")+`]}`)
		return id, token
	}
	ada, adaToken := muting("ada", "assignments")
	_, bobToken := muting("bob", "status_changes")
	cleo, cleoToken := muting("cleo", "mentions")
	_, doraToken := muting("dora", "replies")
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	s.permit(t, s.owner, s.flow, []matrixChange{allow(s.roles(t)["Owner"], edge)}, 200, "")

	// An assignment is muted, and the mention in the same change is not.
	s.newItem(t, s.list.ID, "Assigned", assignment("", ada)+`,"description":"[@Ada](mention:`+ada+`)"`)
	s.settle(t)
	s.requireInbox(t, adaToken, "all", `mention by reasoning on WHY-1: created description "@reasoning-ada"`)
	followed := s.newItem(t, s.list.ID, "Followed", "")
	s.settle(t)
	for _, token := range []string{adaToken, bobToken, cleoToken, doraToken} {
		s.follow(t, token, "PUT", followed.ID, 200, "")
	}
	followed, _ = s.editItem(t, s.owner, followed, assignment("", ada), 200, "")
	s.settle(t)
	s.requireInbox(t, adaToken, "assigned_work_items")
	s.requireArrived(t, adaToken, "mention WHY-1")
	followed, _ = s.editItem(t, s.owner, followed, assignment(""), 200, "")
	s.settle(t)
	s.editItem(t, s.owner, followed, assignment("", ada)+`,"title":"Again"`, 200, "")
	s.settle(t)
	s.requireInbox(t, adaToken, "all", "subscribed by reasoning on WHY-2: updated title | subscribed by reasoning on WHY-2: updated assignees", `mention by reasoning on WHY-1: created description "@reasoning-ada"`)

	// Another status is muted, and the other fields of the transition are not.
	for title, changes := range map[string]string{"Only the status": "", "More than the status": `,"title":"Shipping"`} {
		i := s.newItem(t, s.list.ID, title, "")
		s.follow(t, bobToken, "PUT", i.ID, 200, "")
		s.follow(t, doraToken, "PUT", i.ID, 200, "")
		s.editItem(t, s.owner, i, moving(edge)+changes, 200, "")
		s.settle(t)
		var got []string
		for _, e := range s.inbox(t, bobToken, "").Items {
			for _, n := range e.Notifications {
				if n.Item.ID == i.ID {
					got = append(got, n.String())
				}
			}
		}
		var want []string
		if changes != "" {
			want = []string{"subscribed by reasoning on " + i.Key + ": updated title"}
		}
		if !slices.Equal(got, want) {
			t.Errorf("a change of %q tells %q, want %q", title, got, want)
		}
		if got := s.inbox(t, doraToken, "").Items[0].Notifications[0].String(); got != "status by reasoning on "+i.Key+": transitioned Pending to Done" {
			t.Errorf("a change of %q tells %q to whoever hears of the status", title, got)
		}
	}

	// A mention and a reply are muted, and neither comes back as news of the work item.
	discussed := s.newItem(t, s.list.ID, "Discussed", "")
	s.follow(t, cleoToken, "PUT", discussed.ID, 200, "")
	s.settle(t)
	before := s.arrived(t, cleoToken)
	s.said(t, s.owner, discussed.ID, "", "[@Cleo](mention:"+cleo+")")
	discussed, _ = s.editItem(t, s.owner, discussed, `"description":"[@Cleo](mention:`+cleo+`)"`, 200, "")
	s.settle(t)
	s.requireArrived(t, cleoToken, before...)
	discussed, _ = s.editItem(t, s.owner, discussed, `"description":"Nobody"`, 200, "")
	s.settle(t)
	s.editItem(t, s.owner, discussed, `"title":"Talked about","description":"[@Cleo](mention:`+cleo+`)"`, 200, "")
	s.settle(t)
	if got := s.inbox(t, cleoToken, "").Items[0].Notifications[0].String(); got != "subscribed by reasoning on "+discussed.Key+": updated title" {
		t.Errorf("the change tells %q, want only the title", got)
	}
	question := s.said(t, cleoToken, discussed.ID, "", "When?")
	s.said(t, s.owner, discussed.ID, question.ID, "[@Cleo](mention:"+cleo+") Monday")
	s.settle(t)
	s.requireInbox(t, cleoToken, "replies", `reply by reasoning on `+discussed.Key+`: commented "@reasoning-cleo Monday"`)

	remark := s.said(t, doraToken, discussed.ID, "", "And then?")
	s.settle(t)
	before = s.arrived(t, doraToken)
	s.said(t, s.owner, discussed.ID, remark.ID, "Nothing")
	s.settle(t)
	s.requireArrived(t, doraToken, before...)
}

// testUnreachedDueDates has an assignee who lost the access and gets it back before the date.
func testUnreachedDueDates(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "undated", "UND")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "undated-ada", member)
	bob, bobToken := s.member(t, "undated-bob", member)
	muted := `{"events":[` + chosen("assignments", "false", "off", "off") + `,` + chosen("followed_items", "false", "off", "off") + `]}`
	s.settings(t, adaToken, muted)
	s.settings(t, bobToken, muted)
	item := s.newItem(t, s.list.ID, "Ship", assignment("", ada, bob))
	s.replace(t, s.owner, s.w.ID, ada, nil, []workspaceRole{member}, 200, "")
	s.editItem(t, s.owner, item, `"dueDate":"`+inDays(1)+`"`, 200, "")
	support.Poll(t, 30*time.Second, "the due date for the other assignee", func() bool { return slices.Contains(s.arrived(t, bobToken), "due UND-1") })
	s.requireArrived(t, adaToken)
	s.assign(t, s.w.ID, ada, member)
	support.Poll(t, 60*time.Second, "the due date after the access came back", func() bool { return slices.Contains(s.arrived(t, adaToken), "due UND-1") })
	s.requireArrived(t, bobToken, "due UND-1")
}

func testDueNotifications(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "nearing", "NEAR")
	roles := s.roles(t)
	ada, token := s.member(t, "nearing-ada", roles["Member"])
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	s.permit(t, s.owner, s.flow, []matrixChange{allow(roles["Owner"], edge)}, 200, "")
	s.settings(t, token, `{"events":[`+chosen("assignments", "false", "off", "off")+`,`+chosen("followed_items", "false", "off", "off")+`,`+chosen("status_changes", "false", "off", "off")+`]}`)
	tomorrow, today := inDays(1), inDays(0)
	near := s.newItem(t, s.list.ID, "Near", assignment("", ada)+`,"dueDate":"`+inDays(3)+`"`)
	done := s.newItem(t, s.list.ID, "Done", assignment("", ada)+`,"dueDate":"`+inDays(3)+`"`)
	done, _ = s.editItem(t, s.owner, done, moving(edge), 200, "")
	s.editItem(t, s.owner, done, `"dueDate":"`+tomorrow+`"`, 200, "")
	s.newItem(t, s.list.ID, "Nobody", `"dueDate":"`+tomorrow+`"`)
	s.newItem(t, s.list.ID, "Over", assignment("", ada)+`,"dueDate":"`+inDays(-2)+`"`)
	// awaitDue waits until the inbox has notifications of these due dates and no other.
	awaitDue := func(what string, want ...string) {
		t.Helper()
		var got []string
		support.Poll(t, 30*time.Second, what, func() bool {
			got = []string{}
			for _, e := range s.inbox(t, token, "").Items {
				for _, n := range e.Notifications {
					if n.Actor != nil || n.Change != nil || n.Excerpt != "" {
						t.Errorf("the notification is %+v, want one that nobody caused", n)
					}
					got = append(got, n.Kind+" "+n.Item.Key+" "+n.DueDate)
				}
			}
			slices.Sort(got)
			return slices.Equal(got, want)
		})
	}
	// A marker proves that a round passed.
	marker := s.newItem(t, s.list.ID, "Marker", assignment("", ada)+`,"dueDate":"`+today+`"`)
	awaitDue("the due date of the marker", "due NEAR-5 "+today)

	near, _ = s.editItem(t, s.owner, near, `"dueDate":"`+tomorrow+`"`, 200, "")
	awaitDue("the due date that came near", "due NEAR-1 "+tomorrow, "due NEAR-5 "+today)
	s.sort(t, token, `{"groupKeys":["item:`+near.ID+`"],"isRead":true}`, inboxCounts{All: 1, Unread: 1})
	// Another date starts anew, and the former one goes.
	near, _ = s.editItem(t, s.owner, near, `"dueDate":"`+today+`"`, 200, "")
	awaitDue("the changed due date", "due NEAR-1 "+today, "due NEAR-5 "+today)
	s.requireCounts(t, token, inboxCounts{All: 2, Unread: 2})
	near, _ = s.editItem(t, s.owner, near, `"dueDate":"`+tomorrow+`"`, 200, "")
	s.editItem(t, s.owner, marker, `"dueDate":"`+tomorrow+`"`, 200, "")
	awaitDue("the later due date of the marker", "due NEAR-1 "+tomorrow, "due NEAR-5 "+tomorrow)
	// The one that was read already is no news.
	s.requireCounts(t, token, inboxCounts{All: 1, Unread: 1})
	s.editItem(t, s.owner, near, `"dueDate":""`, 200, "")
	awaitDue("the end of a due date", "due NEAR-5 "+tomorrow)
}

func testLocalDueDates(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "zoning", "ZONE")
	member := s.roles(t)["Member"]
	ahead, aheadToken := s.member(t, "zoning-ahead", member)
	behind, behindToken := s.member(t, "zoning-behind", member)
	// The calendars of the two always show different days.
	apiHTTP(t, s.base, "PATCH", "auth/me/preferences", `{"timeZone":"Pacific/Kiritimati"}`, aheadToken, 200, "")
	s.settings(t, behindToken, `{"timeZone":"Pacific/Pago_Pago"}`)
	east, err := time.LoadLocation("Pacific/Kiritimati")
	if err != nil {
		t.Fatal(err)
	}
	s.newItem(t, s.list.ID, "Ship", assignment("", ahead, behind)+`,"dueDate":"`+time.Now().In(east).AddDate(0, 0, 1).Format(time.DateOnly)+`"`)
	support.Poll(t, 30*time.Second, "the due date in the east", func() bool { return slices.Contains(s.arrived(t, aheadToken), "due ZONE-1") })
	s.newItem(t, s.list.ID, "Marker", assignment("", behind)+`,"dueDate":"`+time.Now().In(east).AddDate(0, 0, -1).Format(time.DateOnly)+`"`)
	support.Poll(t, 30*time.Second, "the marker in the west", func() bool { return slices.Contains(s.arrived(t, behindToken), "due ZONE-2") })
	s.settle(t)
	s.requireArrived(t, behindToken, "assigned_item ZONE-1", "assigned_item ZONE-2", "due ZONE-2")
}
