# CORVEX Panel Frontend Design

## Intent

Build CORVEX Panel frontend for Minecraft server administrators. UI must preserve reference style while remaining usable when external assets, network, or API are unavailable.

## Goals

- Match `docs/reference/corvex_panel_design_system.md`: Obsidian Bento, dark navy surfaces, electric blue actions, slate hairlines, Red Hat Text / Radio Canada Big / Fira Code roles, 240px desktop sidebar, 35/65 overview grid.
- Bundle runtime assets locally through Vite production build.
- Embed built frontend into Go binary later through `go:embed`.
- Provide dashboard, server control, live console, metrics, file manager, Discord settings, backups, tasks, plugins, users, and ports surfaces.
- Keep controls operable if API is offline: show explicit state, preserve local UI state, avoid blank screens.
- Show connection warning when browser loses network connection.
- Reserve logo slot for a future project asset without inventing a text or CSS logo.

## Non-goals

- No real backend integration beyond typed API boundaries and mock/demo fallback during frontend development.
- No online CDN dependency for icons, styles, charts, editor, or app logic.
- No generated logo, text logo, emoji logo, CSS-drawn logo, or image fallback pretending to be the project logo.
- No automatic retry loop that creates request storms.

## Anti-goals

- Blank page when a lazy asset or API request fails.
- External font failure changing layout or blocking app startup.
- Decorative UI replacing operational data.
- Icon-only controls without accessible names.

## Constraints

- React 18 + TypeScript + Vite.
- Tailwind CSS compiled at build time.
- `lucide-react` bundled locally for interface icons.
- Recharts bundled locally for charts.
- Monaco editor loaded from a local Vite chunk; failure gets an editor error state with plain textarea fallback.
- Google Fonts may enhance typography only. App must use system fallback when unavailable.
- Production output: `frontend/dist/`, later embedded by Go.
- Logo asset path reserved at `frontend/public/brand/corvex-logo.svg`; file may remain absent until user supplies it.
- When logo asset is absent, render empty fixed-size slot with no replacement text or CSS mark.
- Offline banner copy: `Tidak terhubung ke internet. Beberapa data live dan integrasi Discord mungkin tidak tersedia.`
- Connection banner must be accessible, visible, dismissible for current session, and reappear when connection state changes back to offline.
- Responsive: sidebar drawer below 1024px; bento grid stacks below 1024px.
- Respect `prefers-reduced-motion`.

## Approaches

### A. React + Vite + bundled assets — selected

Build one typed React app with route-level components. Vite emits local JS/CSS/chunks. Static asset failures are handled by an error boundary and per-component fallback states. Best match for the existing reference and future live console/file editor needs.

### B. React + CSS Modules

Removes Tailwind build vocabulary but requires more CSS files and slower reuse of the reference token system. Not selected because the reference already maps directly to Tailwind tokens.

### C. HTML/CSS/JS

Smallest runtime but poor fit for live WebSocket console, editor, charts, modal state, and many API-driven pages. Not selected.

## Design

### Shell

`AppShell` owns connection state, navigation, toast, and error boundary. Desktop has a fixed 240px sidebar. Mobile uses a slide-over drawer and backdrop. Main content uses max width 1440px and page padding 24–32px.

```text
┌────────────── 240px sidebar ──────────────┬──────────── workspace ────────────┐
│ [logo slot]                               │ Header: page title + connection    │
│ My Servers                               │ warning when offline                │
│ Discord Bot                              │                                    │
│ Panel Settings                           │ ┌──── 35% left ────┬─ 65% right ┐ │
│ Server settings                          │ │ server/control   │ metrics    │ │
│ Backend status                           │ │ quick actions    │ console    │ │
│ User                                     │ └───────────────────┴───────────┘ │
└──────────────────────────────────────────┴────────────────────────────────────┘
```

### Logo slot

`BrandMark` renders an `<img>` only when `frontend/public/brand/corvex-logo.svg` exists or API/config provides a valid URL. It uses an empty 32px/48px slot when missing. It never renders text, emoji, initials, SVG path replacement, gradient, or CSS shape.

### Offline and API failure

`useConnectionStatus` listens to `online`, `offline`, and a low-frequency health check. `ConnectionBanner` displays the exact offline message above page content. API hooks expose `{data, loading, error, retry}`. Failed route chunks are caught by `RouteErrorBoundary`, showing the failed page name, short explanation, and reload action. Charts show an empty state; editor falls back to textarea; icons remain absent only if their local chunk fails.

### Pages

- Auth: Login and first-time setup.
- Overview: server cards, lifecycle actions, CPU/RAM/player metrics, recent console, backend status.
- Console: 5,000-line client scrollback, search/filter, command input, reconnect state.
- File manager: breadcrumb, file list, upload, download, editor, archive actions.
- Discord: setup fields, masked token, test connection, channels, role, integration status.
- Tasks: scheduled restart, backup, console command, enable/disable, run history.
- Backups: create, retention, restore with confirmation.
- Plugins: local/API-ready search and install surface; offline cache state.
- Users: role and permission management.
- Ports: reserved and active port inventory.

## Component boundaries

- `src/components/layout/AppShell.tsx`: shell, sidebar, outlet, banner.
- `src/components/layout/Sidebar.tsx`: navigation and status footer.
- `src/components/brand/BrandMark.tsx`: empty-safe logo slot.
- `src/components/system/ConnectionBanner.tsx`: offline warning.
- `src/components/system/AppErrorBoundary.tsx`: route/chunk failure recovery.
- `src/components/ui/*`: Button, Card, Badge, Table, Tabs, Modal, Toast.
- `src/hooks/useConnectionStatus.ts`: browser connectivity state.
- `src/hooks/useApi.ts`: typed fetch, retry, error normalization.
- `src/hooks/useWebSocket.ts`: authenticated WS, heartbeat/reconnect backoff.
- `src/lib/api.ts`: request helpers and response types.
- `src/lib/assets.ts`: local asset paths and optional logo detection.
- `src/pages/*`: route-level views.
- `src/types/*`: shared API/domain types.

## Asset policy

- Runtime-critical assets are generated in `dist`; no CDN scripts or styles.
- Fonts use `@font-face` only if local font files are later added; current stack uses named families plus system fallbacks.
- Logo directory is reserved and ignored when empty.
- `onError` on image assets removes broken source and leaves slot empty.
- No CSS pseudo-element creates a logo replacement.
- Build must succeed with missing logo file.

## Verification

- `npm run typecheck` passes with strict TypeScript.
- `npm run build` passes with no network access after dependencies are installed.
- Browser test verifies: missing logo leaves empty slot; offline banner appears; route chunk error shows recovery state; editor fallback opens; dashboard remains readable on mobile.
- Lighthouse-like manual check: keyboard focus visible, color contrast readable, no icon-only unlabeled controls.

## Builder calls

- Use native browser online/offline events plus a 30-second health check; no state library added.
- Use `fetch` wrapper and React hooks; no API client package added.
- Use CSS/Tailwind fallback fonts instead of downloading font files until license/asset files are supplied.
- Keep logo path stable at `public/brand/corvex-logo.svg` so user can add the project icon later without code changes.
