<!-- impeccable:product-schema 1 -->

# Grindstone

This file says who the product is for and what it has to do. [`DESIGN.md`](DESIGN.md) says how it looks and moves, and holds every value. Where the two seem to differ on the interface, `DESIGN.md` wins.

## Platform

web

## Stack

The client-rendered Nuxt application uses Vue, Tailwind and Lucide icons. Text uses system fonts only, and no font file is loaded. The application talks to the Go service through the shared API client.

## Users

Team members navigate projects and track work. Workspace owners manage membership and settings. Administrators manage access across the application.

## Product Purpose

Give teams a shared record of work, its status and its owners across projects, folders and lists. It is a working tool that stays open all day.

## Operating Context

People move between workspaces on desktop and phone, in English or Indonesian, in a light or dark theme. The current identity and workspace determine which destinations they can open.

## Product Principles

- Keep the current location clear while moving between projects.
- Let people inspect a work item without losing their place.
- Show the same work in list and board views, with the same access rules.
- Let the work stand out. The shell stays neutral, and strong color belongs to status, active filters, notifications and banners.
- Stay dense but calm. Compact controls and small text keep much work in view, and alignment gives the space instead of large padding.
- Give emphasis two meanings. The primary color means "do this", with one primary button per view. Violet means "this is on".
- Name the role of a color, such as `primary` or `surface`, never its hex value, so that the accents people pick and the dark theme keep working.

## Accessibility & Inclusion

- Preserve keyboard navigation with a visible focus ring, touch targets, theme preferences and reduced motion.
- Pair the color of a status with its label and an icon.
- Keep the text that people must read out of the tertiary and placeholder greys, and off fills where it falls below a contrast of 4.5:1.
- Give the count of a notification an accessible label.
