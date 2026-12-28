---
version: alpha
name: ClickUp Workspace UI
description: Dense, neutral productivity UI with a black app rail, near-white surfaces, one violet highlight color, and status colors that carry the meaning.
colors:
  # Core
  primary: "#202020"
  on-primary: "#FFFFFF"
  primary-pressed: "#646464"
  primary-subtle: "#F0F0F0"
  theme: "#6049E7"
  theme-hover: "#553ED0"
  theme-text: "#5A43D6"
  theme-subtle: "#F0F1FF"
  theme-subtle-hover: "#E5E6FF"
  theme-border: "#D9DAFF"
  on-theme: "#FFFFFF"
  # Surfaces
  surface: "#FFFFFF"
  surface-sidebar: "#F9F9F9"
  surface-subtle: "#FCFCFC"
  surface-rail: "#000000"
  surface-tooltip: "#202020"
  # Text
  text: "#202020"
  text-secondary: "#646464"
  text-tertiary: "#838383"
  text-placeholder: "#8D8D8D"
  text-disabled: "#BBBBBB"
  link: "#0B68CB"
  # Borders
  border-low: "#F0F0F0"
  border: "#E8E8E8"
  border-high: "#CECECE"
  border-input: "#8D8D8D"
  # Feedback
  danger: "#E5484D"
  danger-text: "#C62A2F"
  danger-subtle: "#FFEFEF"
  success: "#30A46C"
  success-text: "#18794E"
  success-subtle: "#E9F9EE"
  warning: "#FFC53D"
  warning-text: "#915930"
  warning-subtle: "#FFF3D0"
  notification: "#E93D82"
  # Status fills
  status-red: "#C62A2F"
  status-yellow: "#FFC53D"
  status-purple: "#5A43D6"
  status-green: "#299764"
typography:
  title:
    fontFamily: system-ui
    fontSize: 16px
    fontWeight: 600
    lineHeight: 20px
  body:
    fontFamily: system-ui
    fontSize: 14px
    fontWeight: 400
    lineHeight: 16px
  body-strong:
    fontFamily: system-ui
    fontSize: 14px
    fontWeight: 500
    lineHeight: 16px
  card-title:
    fontFamily: system-ui
    fontSize: 14px
    fontWeight: 500
    lineHeight: 20px
  label:
    fontFamily: system-ui
    fontSize: 12px
    fontWeight: 500
    lineHeight: 16px
  tab:
    fontFamily: system-ui
    fontSize: 12px
    fontWeight: 600
    lineHeight: 16px
  micro:
    fontFamily: system-ui
    fontSize: 10px
    fontWeight: 600
    lineHeight: 16px
    letterSpacing: -0.25px
rounded:
  xs: 4px
  sm: 6px
  md: 7px
  lg: 8px
  xl: 10px
  2xl: 12px
  full: 666px
spacing:
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 20px
  2xl: 24px
  3xl: 32px
components:
  button-primary-sm:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.label}"
    rounded: "{rounded.sm}"
    height: 24px
    padding: 0 5px
  button-secondary-md:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text-secondary}"
    typography: "{typography.body-strong}"
    rounded: "{rounded.md}"
    height: 28px
    padding: 0 7px
  chip-active:
    backgroundColor: "{colors.theme-subtle}"
    textColor: "{colors.theme-text}"
    typography: "{typography.label}"
    rounded: "{rounded.2xl}"
    height: 24px
    padding: 4px 6px
  status-pill:
    backgroundColor: "{colors.status-purple}"
    textColor: "{colors.on-theme}"
    typography: "{typography.label}"
    rounded: "{rounded.sm}"
    height: 20px
    padding: 2px 6px 2px 4px
  task-card:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.card-title}"
    rounded: "{rounded.xl}"
  banner-promo:
    backgroundColor: "{colors.theme}"
    textColor: "{colors.on-theme}"
    typography: "{typography.body-strong}"
    height: 44px
    padding: 10px 16px
  banner-warning:
    backgroundColor: "{colors.warning-subtle}"
    textColor: "{colors.text}"
    typography: "{typography.body}"
    height: 44px
    padding: 10px 16px
  counter-notification:
    backgroundColor: "{colors.notification}"
    textColor: "{colors.on-theme}"
    rounded: "{rounded.full}"
    height: 16px
    padding: 0 6px
  menu:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.2xl}"
    padding: 8px 0
---

# DESIGN.md: ClickUp Workspace UI

Taken from the ClickUp web app (v3 interface, light theme, black accent, Board view) on 28 December 2026.

**How to read the values.** Most were measured on the rendered page. Items marked † come from ClickUp's stylesheet because the component was not on screen. ClickUp's own token names appear as `--cu-*`.

## Overview

A working tool that stays open all day. The interface is compact and mostly grey, so the colors people assign to their work stand out.

- **Neutral shell, colored content.** Navigation, buttons and text are black, white or grey. Strong color is kept for status, active filters, notifications and banners.
- **Dense but calm.** Controls are 24–28px tall and text is 12–14px. Space comes from alignment and light surfaces, not large padding.
- **Soft edges.** Corners run 6–12px. Borders are hairlines, and shadows are barely visible at rest.
- **Two roles for emphasis.** Black means "do this" (primary action, selected tab). Violet means "this is on" (active filter, highlighted state).

## Colors

### Roles

| Role         | Hex       | ClickUp token                  | Use                                 |
| ------------ | --------- | ------------------------------ | ----------------------------------- |
| Primary      | `#202020` | `--cu-background-primary`      | Main action, selected tab underline |
| Theme        | `#6049E7` | `--cu-background-theme`        | Promo banner, highlight fills       |
| Theme text   | `#5A43D6` | `--cu-content-theme`           | Text and icons on violet tints      |
| Theme subtle | `#F0F1FF` | `--cu-background-theme-subtle` | Active filter chips                 |
| Surface      | `#FFFFFF` | `--cu-background-main`         | Content area, cards, menus          |
| Sidebar      | `#F9F9F9` | `--cu-background-main-dark`    | Sidebar and recessed areas          |
| Rail         | `#000000` | none                           | App rail only                       |
| Border       | `#E8E8E8` | `--cu-border-default`          | Dividers, secondary buttons         |
| Notification | `#E93D82` | `--cu-background-notification` | Unread counters only                |

`primary` follows the accent a user picks. The accents are purple, neon blue, azure blue, teal, mint, orange, pink, violet, brown, black and custom. This file records the black accent. Build against the role name, not the hex value.

### Text

| Level       | Hex       | Contrast on white | Use                                |
| ----------- | --------- | ----------------- | ---------------------------------- |
| Default     | `#202020` | 16.3:1            | Titles, active items, card names   |
| Secondary   | `#646464` | 5.9:1             | Navigation, breadcrumbs, idle tabs |
| Tertiary    | `#838383` | 3.8:1             | Non-essential icons and hints      |
| Placeholder | `#8D8D8D` | 3.3:1             | Placeholders                       |
| Disabled    | `#BBBBBB` | 1.9:1             | Disabled controls                  |

### Interaction overlays

Neutral states use transparent black, so they work on any light surface.

| State                    | Value              |
| ------------------------ | ------------------ |
| Hover on white           | `rgba(0,0,0,.024)` |
| Selected or resting fill | `rgba(0,0,0,.06)`  |
| Hover on a resting fill  | `rgba(0,0,0,.09)`  |
| Pressed                  | `rgba(0,0,0,.12)`  |

### Status palette

Users choose status colors from this set.

| Name   | Fill      | Name             | Fill      |
| ------ | --------- | ---------------- | --------- |
| Grey   | `#646464` | Teal             | `#067A6F` |
| Red    | `#C62A2F` | Mint             | `#00B499` |
| Orange | `#ED5F00` | Azure blue       | `#0880EA` |
| Yellow | `#FFC53D` | Neon blue        | `#3451B2` |
| Green  | `#299764` | Purple           | `#5A43D6` |
| Pink   | `#CB1D63` | Violet           | `#9C2BAD` |
| Brown  | `#A18072` | Closed (default) | `#18794E` |

Red and purple carry white text. Yellow carries dark text. White text falls below 4.5:1 on mint, orange, brown, green and azure blue, so avoid small white labels on those.

### AI gradient

`linear-gradient(90deg, #8930FD 0%, #FF02F0 100%)`, reserved for AI features. The soft version runs `#F2FAFD → #FAF8FF → #FFEFFE`.

### Dark theme †

| Role             | Light     | Dark                                  |
| ---------------- | --------- | ------------------------------------- |
| Surface          | `#FFFFFF` | `#111111`                             |
| Recessed surface | `#F9F9F9` | `#090909`                             |
| Menu             | `#FFFFFF` | `#191919`                             |
| Text             | `#202020` | `#EEEEEE`                             |
| Secondary text   | `#646464` | `#B4B4B4`                             |
| Border           | `#E8E8E8` | `#2A2A2A`                             |
| Primary          | `#202020` | `#EEEEEE`, with `rgba(0,0,0,.9)` text |
| Theme            | `#6049E7` | `#6347EA`                             |
| Theme text       | `#5A43D6` | `#A89FFF`                             |
| Theme subtle     | `#F0F1FF` | `#221B53`                             |
| Danger text      | `#C62A2F` | `#FF8589`                             |
| Success text     | `#18794E` | `#3DD68C`                             |
| Warning text     | `#915930` | `#FFCC4D`                             |

The black accent inverts to near-white in dark mode. Overlays switch from transparent black to transparent white.

## Typography

System fonts only, so text looks native and loads instantly:

```css
font-family:
  -apple-system, system-ui, "Segoe UI Variable Text", "Segoe UI", Roboto, "Helvetica Neue",
  Helvetica, Arial, sans-serif;
```

| Style        | Size / line | Weight                | Use                                                |
| ------------ | ----------- | --------------------- | -------------------------------------------------- |
| Title        | 16 / 20     | 600                   | Sidebar title                                      |
| Body         | 14 / 16     | 400                   | Navigation rows, breadcrumbs, banner text          |
| Body strong  | 14 / 16     | 500                   | Buttons, "Add Task"                                |
| Card title † | 14 / 20     | 500                   | Task names, 2 lines visible                        |
| Label        | 12 / 16     | 500                   | Small buttons, chips, status pills, section labels |
| Tab          | 12 / 16     | 600                   | View tabs, selected and idle                       |
| Micro        | 10 / 16     | 600, −0.25px tracking | Rail labels                                        |

- **Headings †:** 28, 24, 20, 18, 16 and 14px for H1–H6, at 600 or 700 weight and 1.25 line height.
- **Long-form text †:** 1.5 line height at 12, 14 or 16px.
- **Hierarchy:** change weight and color before size. Most of the screen uses only 12px and 14px.

## Layout

The spacing scale steps by 4px: 4, 8, 12, 16, 20, 24, 28, 32, 36, 40, 44, 48. Inside controls, 4px is the usual gap between icon and label.

```text
┌──────────────────────── Top bar, 40px ─────────────────────────┐
├──────┬───────────┬─────────────────────────────────────────────┤
│ Rail │ Sidebar   │ Banners, 44px each (optional)               │
│ 52px │ 256px     │ Breadcrumb and actions, 38px                │
│      │           │ View tabs, 36px                             │
│      │           │ View toolbar, 41px                          │
│      │           │ Canvas, 16px left inset                     │
└──────┴───────────┴─────────────────────────────────────────────┘
```

- **Rail:** 6px from the window edge, 8px corners, 20px icons in 32px hit areas.
- **Sidebar:** 28px rows with a 2px gap. Each nesting level indents 18px and has a thin guide line.
- **Board:** 264px columns with 8px gaps. The canvas scrolls sideways, and columns never shrink to fit.
- **Breakpoints †:** 1200, 992, 768 and 544px are the main ones.

## Elevation & Depth

Depth comes from a hairline ring plus a faint shadow. Prefer the ring to a solid border on floating or white-on-white surfaces.

| Level   | Shadow                                                                                      | Use                        |
| ------- | ------------------------------------------------------------------------------------------- | -------------------------- |
| Rest    | `0 0 1px rgba(0,0,0,.27), 0 1px 2px rgba(0,0,0,.055)`                                       | Search field, task cards † |
| Hover   | `0 0 1px rgba(0,0,0,.27), 0 1px 3px rgba(0,0,0,.106), 0 1px 2px -1px rgba(0,0,0,.106)`      | Hovered cards †            |
| Menu    | `0 0 1px rgba(0,0,0,.27), 0 4px 6px -1px rgba(0,0,0,.106), 0 2px 4px -2px rgba(0,0,0,.106)` | Menus and dropdowns †      |
| Overlay | `rgba(0,0,0,.6)` backdrop                                                                   | Modals †                   |

## Shapes

| Radius | Use                                                      |
| ------ | -------------------------------------------------------- |
| 6px    | Small buttons (24px tall), status pills                  |
| 7px    | Medium buttons (28px tall), sidebar rows                 |
| 8px    | Rail, large buttons (32px tall), bottom of board columns |
| 10px   | Task cards †                                             |
| 12px   | Filter chips, top of board columns, menus †, modals †    |
| Full   | Search, avatars, counters                                |

Radius grows with height. Nested items use a smaller radius than their container.

**Icons** are simple outlines: 16px by default, 20px in the rail. They take the text color of their control.

## Components

### Buttons

| Type             | Fill      | Text             | Border                     |
| ---------------- | --------- | ---------------- | -------------------------- |
| Primary          | `#202020` | White            | None                       |
| Secondary        | White     | `#646464`        | 1px `#E8E8E8`              |
| Ghost            | None      | `#646464`        | None                       |
| On violet banner | None      | White            | 1px `rgba(255,255,255,.4)` |
| On light banner  | None      | `rgba(0,0,0,.9)` | 1px `rgba(0,0,0,.2)`       |

- **Sizes:** 24px (12px text), 28px (14px text), 32px (14px text).
- **Split button:** the action and a 20px chevron sit side by side, separated by a hairline. Only the outer corners are rounded.
- **Limit:** one primary button per view.

### Filter chips

24px tall with 12px corners. Active chips use the violet tint, violet text and a `#D9DAFF` border, and state what is applied ("3 Sorts"). Inactive filters collapse to a plain 16px icon.

### View tabs

A colored 16px icon with a 12px semibold label. The selected tab has `#202020` text and a 2px black underline on the bar's bottom edge. Idle tabs are `#646464` with no underline.

### Sidebar rows

28px tall, 14px regular text, 7px corners. The selected row gets `rgba(0,0,0,.06)` and `#202020` text. Weight stays the same, so labels don't shift.

### Board column

- **Tint:** the status color over white, at 5% for red and purple, 10% for grey and 15% for yellow.
- **Header:** 40px tall with 8px padding, holding the status pill and a task count in the status color.
- **Empty column:** shrinks to its header and an "Add Task" button.

### Status pill

20px tall, 6px corners, uppercase 12px medium text, and a progress icon that fills as work moves forward. The default Open status uses `rgba(0,0,0,.06)` with dark text instead of a solid fill.

### Task card †

White, 10px corners, at least 40px tall, with the rest shadow. Hover raises the shadow. Selected or open cards take a primary-colored border. A card being dragged tilts −2° with a stronger shadow.

### Banners

Full width of the content area and 44px tall, stacked above the breadcrumb. Use pale yellow `#FFF3D0` for account limits and solid violet for product prompts. Each has one line of text and outlined buttons.

### Counters

Pink `#E93D82` with white semibold text, fully rounded, 12px or 16px tall. Large counts are capped at "99+".

### Menus, modals and toasts †

- **Menu:** 200–267px wide, 12px corners, 8px vertical padding, `#F0F0F0` dividers.
- **Modal:** white, 12px corners, over a 60% black backdrop.
- **Toast:** bottom left beside the sidebar, at least 320px wide, stacked with 4px gaps.

## Motion †

| Duration | Use                               |
| -------- | --------------------------------- |
| 100ms    | Menu close                        |
| 150ms    | Menu open, with an 8px slide      |
| 200ms    | Default                           |
| 300ms    | Larger movement and color changes |

- **Default easing:** `cubic-bezier(.42, 0, .58, 1)`
- **Snappy easing:** `cubic-bezier(.6, 0, .05, .95)`
- **Reduced motion:** respect `prefers-reduced-motion`, as ClickUp does.

## Accessibility

- **Focus ring †:** `0 0 0 1px #202020, 0 0 0 3px #E0E0E0` on links and checkboxes. Buttons use a single 2px ring.
- **Status:** always pair color with a label and an icon.
- **Yellow text fails.** ClickUp's yellow "Add Task" label reaches only about 1.5:1 on its tint. Use `#915930` there instead (5.3:1).
- **White on notification pink is 3.9:1**, below the 4.5:1 guideline for small text. Give the count an accessible label too.
- **Light greys:** don't use tertiary or placeholder grey for text people must read.

## Do's and Don'ts

**Do**

- Keep the shell neutral and let status colors stand out.
- Use black for the main action and violet for active states.
- Reference roles such as `primary` and `surface`, so accents and dark mode keep working.
- Tint a whole column lightly and save the solid color for its pill.

**Don't**

- Use violet for ordinary buttons when the accent is black.
- Use notification pink for errors. Errors are red.
- Add heavy shadows or thick borders to separate panels.
- Go above 16px text inside the working area.
- Use the AI gradient as decoration.
