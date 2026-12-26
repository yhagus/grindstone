# GitHub Issues

Use `gh` in this repo for issues and specs. Before creating the first issue
in a session, run `gh repo view --json nameWithOwner`. If the result differs
from `yhagus/grindstone`, confirm the target with the user before publishing.

## Working with issues

- Publish a spec or ticket with `gh issue create --title "..." --body-file -`.
  Pass the Markdown body on standard input.
- Fetch a ticket with `gh issue view <n> --json number,title,body,labels,comments`.
- List open issues with `gh issue list --state open`. Filter with `--label` as needed.
- Add or remove labels with `gh issue edit <n> --add-label "..."` or `--remove-label "..."`.
  Use the names in `triage-labels.md`.
- Comment with `gh issue comment <n> --body "..."`. Post the reason for closing
  before running `gh issue close <n>`, even if the issue might already be closed.

## Relationships

- Create a sub-issue with `--parent <parent>` or link an existing ticket with
  `gh issue edit <parent> --add-sub-issue <child>`. If unavailable, put
  `Part of #<parent>` in the child and add it to the parent's task list.
- Set dependencies with `--blocked-by <n>,<n>` at creation or
  `gh issue edit <child> --add-blocked-by <blocker>` afterward.
  If unavailable, put `Blocked by: #<n>, #<n>` at the top of the child.
- Check `gh issue view <n> --json blockedBy` and any fallback links.
  A ticket is unblocked when every blocker is closed.

## Pull requests as a triage surface

**PRs as a request surface: no.**

## Wayfinding operations

- Keep Notes, Decisions-so-far and Fog in one issue labelled `wayfinder:map`.
- Create a child per question. Label it `wayfinder:research`, `wayfinder:prototype`,
  `wayfinder:grilling` or `wayfinder:task`.
- In map order, pick the first open, unblocked, unassigned child.
  Claim it with `gh issue edit <n> --add-assignee @me` before starting work.
- Comment with the answer, close the child, then add a summary and link
  to Decisions-so-far in the map.
