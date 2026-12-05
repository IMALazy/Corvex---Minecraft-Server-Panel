---
name: "CORVEX Panel — Obsidian Bento"
description: "Modern dark-mode bento dashboard design system for CORVEX Panel, a cross-platform Minecraft server & Discord bridge control panel."
---

## Overview

CORVEX Panel is a high-craft, technical dark-mode control panel built for Minecraft server administrators running Paper, Purpur, Fabric, or Forge instances across Linux and Windows hosts with native Discord integration. The aesthetic is a **Modern Dark-Mode Bento Dashboard**: deep obsidian-navy surfaces, crisp 1px slate hairlines, vibrant electric-blue focal actions, and high-contrast monospace telemetry.

## Colors

The palette anchors on a Deep Slate Navy canvas (`#161922`) with a darker Obsidian Navy sidebar (`#12151D`), Elevated Dark Slate bento cards (`#1E222F`), and a Deep Charcoal console viewport (`#13161F`). Vibrant Electric Blue (`#3B82F6`) drives primary actions and active indicators, while semantic hues (`#22C55E` Online, `#EF4444` Error, `#F59E0B` Owner, `#06B6D4` Admin, `#A855F7` Moderator) communicate server and player states at a glance.

```yaml
colors:
  primary: "#3B82F6"
  on-primary: "#091326"
  primary-hover: "#2563EB"
  on-primary-hover: "#FFFFFF"
  primary-container: "#1D3461"
  on-primary-container: "#DBEAFE"
  surface: "#161922"
  on-surface: "#F1F5F9"
  surface-sidebar: "#12151D"
  on-surface-sidebar: "#CBD5E1"
  surface-card: "#1E222F"
  on-surface-card: "#E2E8F0"
  surface-elevated: "#252B3B"
  on-surface-elevated: "#F8FAFC"
  surface-console: "#13161F"
  on-surface-console: "#E2E8F0"
  muted: "#94A3B8"
  outline: "#2A3042"
  outline-sidebar: "#252A3A"
  success: "#22C55E"
  on-success: "#052E16"
  success-container: "#143326"
  on-success-container: "#4ADE80"
  error: "#EF4444"
  on-error: "#1F0707"
  error-container: "#3B181E"
  on-error-container: "#FCA5A5"
  warning: "#F59E0B"
  on-warning: "#1C1917"
  role-owner: "#F59E0B"
  on-role-owner: "#1C1917"
  role-admin: "#06B6D4"
  on-role-admin: "#083344"
  role-mod: "#A855F7"
  on-role-mod: "#1E0B36"
```

## Typography

CORVEX Panel pairs **Red Hat Text** for crisp geometric headings and navigation with **Radio Canada Big** for dense UI labels and metadata, and **Fira Code** for server logs, IP:Port addresses, JVM flags, and file/config editing.

Icons: Lucide

```yaml
typography:
  display-lg:
    fontFamily: "Red Hat Text"
    fontSize: 36px
    fontWeight: 700
    lineHeight: 42px
    letterSpacing: -0.5px
  display-lg-mobile:
    fontFamily: "Red Hat Text"
    fontSize: 28px
    fontWeight: 700
    lineHeight: 34px
    letterSpacing: -0.25px
  headline-lg:
    fontFamily: "Red Hat Text"
    fontSize: 24px
    fontWeight: 700
    lineHeight: 30px
    letterSpacing: -0.25px
  headline-md:
    fontFamily: "Red Hat Text"
    fontSize: 18px
    fontWeight: 600
    lineHeight: 24px
    letterSpacing: 0px
  title-md:
    fontFamily: "Red Hat Text"
    fontSize: 15px
    fontWeight: 600
    lineHeight: 20px
    letterSpacing: 0px
  body-md:
    fontFamily: "Radio Canada Big"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 20px
    letterSpacing: 0px
  body-sm:
    fontFamily: "Radio Canada Big"
    fontSize: 12px
    fontWeight: 400
    lineHeight: 16px
    letterSpacing: 0px
  label-lg:
    fontFamily: "Radio Canada Big"
    fontSize: 13px
    fontWeight: 600
    lineHeight: 18px
    letterSpacing: 0.1px
  label-sm:
    fontFamily: "Radio Canada Big"
    fontSize: 11px
    fontWeight: 600
    lineHeight: 14px
    letterSpacing: 0.4px
  mono-sm:
    fontFamily: "Fira Code"
    fontSize: 12px
    fontWeight: 400
    lineHeight: 18px
    letterSpacing: 0px
```

## Layout & Spacing

Desktop uses a fixed `240px` left sidebar paired with a fluid main workspace (`max-w-[1440px]`). The Overview dashboard uses a 2-column asymmetric bento grid (`35%` left stack / `65%` right stack) with `20px` (`gutter-md`) gaps on an `8px` base rhythm. On mobile and tablet (`< 1024px`), the sidebar collapses into a slide-over drawer and the bento grid stacks into a single column.

```yaml
spacing:
  gutter-xs: 4px
  gutter-sm: 8px
  gutter-md: 16px
  gutter-lg: 20px
  gutter-xl: 24px
  section: 32px
  page-margin: 24px
```

## Elevation & Depth

Depth is achieved through **tonal layering and crisp 1px slate hairlines** (`#2A3042` on cards, `#252A3A` on sidebar) rather than heavy drop shadows. Interactive popovers, tooltips, and modals sit on `surface-elevated` (`#252B3B`) with a subtle dark ambient shadow for separation.

## Shapes

Bento cards use a consistent `12px` (`md`) radius. Buttons, inputs, and inner sub-cards step down to `8px` (`DEFAULT`) or `6px` (`sm`) so nested corners stay visually concentric. Status pills and avatars use `full` (`9999px`) or `6px` for Minecraft voxel heads.

```yaml
rounded:
  sm: 6px
  DEFAULT: 8px
  md: 12px
  lg: 16px
  full: 9999px
```

## Motion & Micro-interaction

Interactions feel crisp and immediate: hover states, tab underlines, and copy-to-clipboard feedback settle within `120ms`. Drawers and modals enter with a `200ms` ease-out transition. Only `transform`, `opacity`, and `color` are animated.

```yaml
motion:
  state-change:
    duration: 120ms
    delay: 0ms
    timingFunction: ease-out
  surface-enter:
    duration: 200ms
    delay: 0ms
    timingFunction: cubic-bezier(0.2, 0, 0, 1)
```

## Voice & Content Strategy

Copy is direct, technical, and concise—written in clear English/Indonesian operational terms matching the server admin's workflow. Buttons use action verbs (`Restart`, `Join`, `Copy`, `1-Click Install`, `Save Changes`). Metrics and timestamps use tabular numerals (`tabular-nums`) for scanability.

## Components

Component implementations live as individual HTML sticker sheet files in
`components/`. Each file contains the canonical, styled HTML components with
`<!-- COMPONENT: name -->` comment markers. Read each file before use.

- **Badge** → `@components/badge.html` — `badge-numeric`, `badge-dot`
- **Button** → `@components/button.html` — `button-primary`, `button-icon`, `button-with-icon`
- **Card** → `@components/card.html` — `card-elevated`, `card-action`, `card-interactive`, `card-interactive-2`
- **Table** → `@components/table.html` — `table-standard`, `table-interactive`, `table-selectable`
- **Tabs** → `@components/tabs.html` — `tabs-horizontal`, `tabs-with-icon`
