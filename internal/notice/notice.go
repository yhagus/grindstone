// Package notice puts notifications into words and addresses for the channels that carry them out
// of the application.
package notice

import (
	"cmp"
	"embed"
	"fmt"
	"net/url"
	"strings"
	"text/template"
	"time"

	"grindstone/internal/biz"
)

//go:embed texts
var files embed.FS

// texts has the template of every supported language. One that is missing is a build defect.
var texts = func() map[biz.Language]*template.Template {
	parsed := map[biz.Language]*template.Template{}
	for _, language := range biz.Languages() {
		parsed[language] = template.Must(template.ParseFS(files, "texts/"+string(language)+".txt"))
	}
	return parsed
}()

var indonesianMonths = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// hiddenRules name a rule of which the recipient may only know that it was one.
var hiddenRules = map[biz.Language]string{biz.English: "An automation", biz.Indonesian: "Sebuah otomatisasi"}

// Text says what happened in one line, without naming the work item or page and without quoting it.
func Text(language biz.Language, n biz.InboxNotification) (string, error) {
	var text strings.Builder
	actor := cmp.Or(n.Actor.Name, n.Automation.RuleName)
	if n.Automation.Hidden {
		actor = hiddenRules[language.OrDefault()]
	}
	err := texts[language.OrDefault()].Execute(&text, struct{ Kind, Actor, Change, StatusBefore, StatusAfter, Due string }{
		string(n.Kind), actor, string(n.Change), n.StatusBefore, n.StatusAfter, date(language, n.DueDate)})
	if err != nil {
		return "", fmt.Errorf("render notification: %w", err)
	}
	return strings.TrimSpace(text.String()), nil
}

// PageWord is what a page is called.
func PageWord(language biz.Language) string {
	if language == biz.Indonesian {
		return "Halaman"
	}
	return "Page"
}

// date writes a day that is given as YYYY-MM-DD.
func date(language biz.Language, day string) string {
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	month := d.Month().String()
	if language == biz.Indonesian {
		month = indonesianMonths[d.Month()-1]
	}
	return fmt.Sprintf("%d %s %d", d.Day(), month, d.Year())
}

// Links leads to the pages of one workspace. Base is WEB_APP_URL without a slash at its end.
type Links struct{ Base, Slug string }

// Item returns the address of the work item.
func (l Links) Item(i biz.ItemReference) string {
	return l.Base + "/" + l.Slug + "/work-items/" + i.Key
}

// Page returns the address of the page with id.
func (l Links) Page(id string) string { return l.Base + "/" + l.Slug + "/pages/" + id }

// Notification returns the address of what the notification is about: a work item or a page, or a
// comment or an approval request there. A comment leads to the text of the page that its thread is about.
func (l Links) Notification(n biz.InboxNotification) string {
	if n.Approval != nil {
		return l.Item(n.Item) + "?" + url.Values{"approval": {n.Approval.RequestID}}.Encode()
	}
	about := l.Item(n.Item)
	if n.Page.ID != "" {
		about = l.Page(n.Page.ID)
	}
	if n.CommentID == "" {
		return about
	}
	return about + "?" + url.Values{"comment": {n.CommentID}}.Encode()
}

// Inbox returns the address of the inbox.
func (l Links) Inbox() string { return l.Base + "/" + l.Slug + "/inbox" }
