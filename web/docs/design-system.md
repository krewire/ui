# Krewire UI Design System

The visual language shared by the `.kiw` components, KrewireCSS and the
prebuilt `dist/krewire.css`. Every value below is read from
`css/src/tokens.css` (or the file named next to it); the Go API exposes the
same values as `styles.LightTheme` and `styles.DarkTheme`, which are parsed
from that stylesheet at init.

## 1. Principles

1. **Tokens first.** Brand colour, radius, surfaces and motion are CSS custom
   properties on `:root`. Override them on `:root` or on any container instead
   of copying the stylesheet.
2. **Classes over custom CSS.** Components and pages are assembled from
   semantic classes (`btn`, `card`, `badge`, `alert`, …) and utilities
   (`flex`, `gap-4`, `text-muted`, …).
3. **Prefix-free by default.** Class names and runtime attributes have no
   prefix (`styles.DefaultPrefix == ""`, `ts.DefaultPrefix == ""`). Pass
   `styles.WithPrefix("kui-")` and `ts.WithPrefix("kui-")` to emit
   `kui-btn`, `data-kui-toggle` and so on.
4. **Cascade layers.** Output is ordered `@layer base, components, utilities;`
   so Tailwind CSS (or your own utilities) override components without
   `!important`. `styles.WithTailwindCompat(true)` emits only tokens and
   components, leaving `base` and `utilities` to Tailwind.
5. **One theme, two modes.** Light values live on `:root`; dark values on
   `[data-theme="dark"]`, `html.dark` and `.dark`.

## 2. Colour: Deep Carbon-Emerald

Carbon neutrals with an emerald brand colour; the light theme is pure white
and near-black ink, the dark theme is deep carbon.

### Surfaces and text

| Token | Light | Dark |
|---|---|---|
| `--bg` | `#FFFFFF` | `#090C0A` |
| `--bg-2` | `#F6F8F7` | `#101512` |
| `--bg-3` | `#ECEFEE` | `#171E1A` |
| `--bg-subtle` | `rgba(17, 22, 19, 0.035)` | `rgba(242, 245, 243, 0.04)` |
| `--surface` | `#FFFFFF` | `#111714` |
| `--surface-muted` | `#F6F8F7` | `#171E1A` |
| `--fg` | `#111613` | `#F2F5F3` |
| `--fg-muted` | `#525B56` | `#93A098` |
| `--fg-subtle` | `#78827C` | `#647169` |
| `--border` | `#E2E7E4` | `#202924` |
| `--border-subtle` | `#EDF1EE` | `#161D19` |
| `--border-focus` | `#39D353` | `#39D353` |

### Brand and semantic colours

| Token | Light | Dark |
|---|---|---|
| `--primary` | `#39D353` | `#39D353` |
| `--primary-content` | `#06130B` | `#06130B` |
| `--primary-hover` | `#2FC449` | `#4CE066` |
| `--primary-active` | `#26A93E` | `#39D353` |
| `--primary-subtle` | `rgba(57, 211, 83, 0.12)` | `rgba(57, 211, 83, 0.16)` |
| `--secondary` | `#FFFFFF` | `#121915` |
| `--secondary-content` | `#111613` | `#F2F5F3` |
| `--secondary-hover` | `#ECFDF0` | `#18261E` |
| `--accent` | `#15803D` | `#22C55E` |
| `--accent-content` | `#FFFFFF` | `#06130B` |
| `--accent-hover` | `#166534` | `#16A34A` |
| `--success` / `--success-content` | `#22C55E` / `#052E16` | `#39D353` / `#06130B` |
| `--info` / `--info-content` | `#0EA5E9` / `#FFFFFF` | `#38BDF8` / `#082F49` |
| `--warning` / `--warning-content` | `#F59E0B` / `#1C1917` | `#FBBF24` / `#1C1917` |
| `--error` / `--error-content` | `#F43F5E` / `#FFFFFF` | `#FB7185` / `#1F0A10` |

### Glass surfaces

| Token | Light | Dark |
|---|---|---|
| `--surface-glass` | `rgba(255, 255, 255, 0.72)` | `rgba(16, 21, 18, 0.68)` |
| `--surface-glass-strong` | `rgba(255, 255, 255, 0.86)` | `rgba(16, 21, 18, 0.84)` |
| `--surface-glass-subtle` | `rgba(246, 248, 247, 0.56)` | `rgba(16, 21, 18, 0.46)` |
| `--border-glass` | `rgba(17, 22, 19, 0.08)` | `rgba(242, 245, 243, 0.10)` |
| `--glass-blur` / `-sm` / `-lg` | `16px` / `10px` / `24px` | `18px` / `12px` / `28px` |

### Aliases

The stylesheet also defines aliases so older markup and other naming schemes
resolve to the same values: `--ui-bg`, `--ui-fg`, `--ui-primary`, … (`--ui-*`
for each colour above), `--base-1` … `--base-3` and their `-content`,
`--neutral`, `--ghost`, `--text`, `--text-muted`, and the brand palette names
`--accent-green`, `--accent-cyan`, `--accent-red`, `--accent-yellow`,
`--accent-purple` (green shades, rose, amber, darker green in this theme).

## 3. Typography

| Token | Value |
|---|---|
| `--ui-font-sans` | `'Inter', system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif` |
| `--ui-font-display` | `'Outfit', 'Inter', system-ui, sans-serif` |
| `--ui-font-mono` | `'Fira Code', 'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace` |

| Size token | Value |
|---|---|
| `--ui-text-2xs` | `0.625rem` (10px) |
| `--ui-text-xs` | `0.6875rem` (11px) |
| `--ui-text-sm` | `0.8125rem` (13px) |
| `--ui-text-base` | `0.90625rem` (14.5px) |
| `--ui-text-md` | `1rem` (16px) |
| `--ui-text-lg` | `1.0625rem` (17px) |
| `--ui-text-xl` … `--ui-text-5xl` | `1.25rem`, `1.5rem`, `1.875rem`, `2.25rem`, `3rem` |

Line height `--ui-leading-none|tight|snug|normal|relaxed|loose`, letter
spacing `--ui-tracking-tighter|tight|normal|wide|wider|widest`, and weights
`--ui-font-normal|medium|semibold|bold|extrabold|black` (400 to 900).

## 4. Spacing, layout and shape

- Spacing on a 4px grid: `--ui-space-0`, `-1` (4px), `-1-5`, `-2`, `-2-5`,
  `-3`, `-3-5`, `-4` (16px), `-5`, `-6`, `-8`, `-10`, `-12`, `-14`, `-16`,
  `-20`, `-24` (96px).
- Page width `--ui-max-width: 82.5rem`; gutters
  `--ui-container-px-sm|md|lg|xl|2xl` (1rem to 3rem); section padding
  `--ui-section-py-sm|md|lg|xl` (2.25rem to 5.5rem).
- Radius: `--ui-radius-xs: 4px`, `--ui-radius-sm: 6px`, `--ui-radius: 8px`,
  `--ui-radius-md: 10px`, `--ui-radius-lg: 12px`, `--ui-radius-xl: 16px`,
  `--ui-radius-round: 9999px` (short aliases `--radius-*`). Buttons derive
  their radius from their height with `--ui-radius-ratio: 0.24`.
- Elevation: `--shadow-sm`, `--shadow`, `--shadow-md`, `--shadow-lg`,
  `--shadow-xl` (and `--ui-shadow-*`), redefined for dark mode.

## 5. Motion, focus and stacking

- Durations `--ui-duration-fast: 120ms`, `--ui-duration-normal: 180ms`,
  `--ui-duration-slow: 280ms`; easing `--ui-ease-default`
  (`cubic-bezier(0.16, 1, 0.3, 1)`) and `--ui-ease-standard`.
- Focus ring `--ui-focus-ring: 2px solid var(--primary)` with
  `--ui-focus-ring-offset: 2px`, applied through `:focus-visible`
  (`css/src/base.css`).
- `prefers-reduced-motion: reduce` disables transitions and reveal motion
  (`animations.css`, `effects.css`, `keyframes.css`, `resets.css`), and the
  runtime shows enter/leave and reveal targets without transitions, skips
  count-up animation, and drops card tilt, magnetic offsets and click pulses.
- Z-index scale `--ui-z-hide` (-1) … `--ui-z-dropdown` (1000),
  `--ui-z-sticky`, `--ui-z-drawer-backdrop`, `--ui-z-drawer`,
  `--ui-z-modal-backdrop`, `--ui-z-modal`, `--ui-z-popover`,
  `--ui-z-tooltip`, `--ui-z-toast` (1600).

## 6. Class inventory

### Semantic components (`css/src/semantic/*.css`)

| Trigger | Classes |
|---|---|
| `btn` | `btn`; sizes `btn-xs`, `btn-sm`, `btn-md`, `btn-lg`, `btn-xl`; variants `btn-primary`, `btn-secondary`, `btn-accent`, `btn-info`, `btn-success`, `btn-warning`, `btn-error` (alias `btn-danger`), `btn-neutral`, `btn-muted`, `btn-outline`, `btn-ghost`, `btn-disabled`; special `btn-sso`, `btn-logout` |
| `badge` | `badge`, `badge-dot`; `badge-primary`, `badge-secondary`, `badge-accent`, `badge-success`, `badge-info`, `badge-warning`, `badge-error`, `badge-neutral`, `badge-muted`; colour names `badge-green`, `badge-cyan`, `badge-red`, `badge-yellow`, `badge-purple`, `badge-gray` |
| `card` | `card`, `card-head`, `card-header`, `card-titles`, `card-title`, `card-subtitle`, `card-badge`, `card-body`, `card-clickable`, `card-featured` |
| `alert` | `alert`, `alert-icon`, `alert-content`, `alert-title`, `alert-message`, `alert-close`; `alert-info`, `alert-success`, `alert-warning`, `alert-error` |
| `form` | `form-group`, `field-input`, `field-required`, `form-hint`, `form-error` |
| `table` | `table-wrapper` |
| `navbar` | `navbar`, `navbar-brand-slot`, `navbar-actions`, `navbar-hamburger`, `navbar-github`, `nav-menu` |
| `drawer` | `drawer`, `drawer-backdrop`, `drawer-panel`, `drawer-head`, `drawer-title`, `drawer-close`, `drawer-body`, `mobile-nav-items` |
| `brand` | `brand`, `brand-icon`, `brand-name` |
| `code-inline` | `code-inline` |
| `theme-switch` | `theme-switch` |
| `app-shell` | `app-shell`, `app-sidebar-wrap`, `app-sidebar`, `app-sidebar-close`, `app-main`, `sidebar-overlay`, `sidebar-heading`, `sidebar-link`, `nav-link` |
| `top-bar` | `brand-badge`, `brand-icon-box`, `metric-card` |

The "trigger" is the class that makes `styles.Compiler` include the whole
block when it purges (`styles.SemanticComponents`); without the trigger, only
the block's rules whose classes the page uses are kept.

### Layout (`layout.css`)

`container`, `container-fluid`, `flex`, `flex-col`, `flex-wrap`, `flex-1`,
`grid`, `grid-1` … `grid-6`, `hstack`, `vstack`, `items-start|center|end`,
`justify-start|center|end|between`, `section-py`, `section-py-sm`,
`section-py-lg`, `bg-grid`, `bg-dots`, `hidden`, `block`, `inline-block`,
`inline-flex`, `shrink-0`.

### Utilities (`utilities.css` and the JIT generator)

About 460 static utilities: spacing (`p-*`, `px-*`, `m-*`, `gap-*`, …),
sizing (`w-*`, `h-*`, `size-*`, `max-w-*`, `min-*`), colour
(`bg-bg`, `bg-surface`, `bg-primary`, `bg-glass`, `text-fg`, `text-muted`,
`text-primary`, `border-border`, `border-primary`, …), type (`text-xs` …
`text-5xl`, `font-*`, `tracking-*`, `leading-*`), effects (`rounded-*`,
`shadow-*`, `ring-*`, `opacity-*`, `backdrop-blur-*`) and position
(`absolute`, `relative`, `sticky`, `inset-*`, `z-*`).

`styles.Compiler` resolves more on demand: responsive prefixes `sm:`, `md:`,
`lg:`, `xl:`, `2xl:`; state prefixes `hover:`, `group-hover:`, `focus:`,
`focus-visible:`, `focus-within:`, `active:`, `disabled:`, `dark:`;
arbitrary values (`w-[320px]`, `bg-[#123456]`, `grid-cols-[240px_1fr]`);
colour opacity (`bg-primary/20`, `text-fg/60`); and, for opacity and
arbitrary-value utilities only, `aria-expanded:`, `aria-selected:`,
`aria-disabled:` and `data-[…]:` variants (`aria-expanded:bg-primary/20`).

### Application shell and widgets (`shell.css`)

`app-shell-v2`, `app-topbar`, `app-body`, `app-body-sidebar`, `app-sidebar-nav`,
`app-sidebar-section`, `app-sidebar-link`, `app-content`, `page-header`
(`-title`, `-subtitle`, `-actions`), `auth-layout`, `auth-card`, `split-pane`,
`scroll-area`, `data-table`, `data-table-wrap`, `dl`, `log-viewer`,
`status-dot` (`-info`, `-warning`, `-error`, `-muted`), `error-state`,
`dropzone`, `otp-group`, `otp-digit`, `password-wrap`, `password-toggle`,
`copy-btn`, `command-backdrop`, `command-dialog`, `command-input`,
`command-list`, `command-item`, `toaster`, `toast-item` (`-info`, `-success`,
`-warning`, `-error`), `metric-grid`, `hero`, `eyebrow`, `footer`,
`footer-inner`.

### Reader and learning layouts (`reader.css`)

Documentation and course pages: `layout`, `chapter`, `crumbs`, `toc-*`,
`code-block-wrapper`, `code-copy-btn`, `chapter-card` (`-head`, `-num`,
`-title`, `-desc`, `-list`), `learning-guide` (`-head`, `-body`, `-meta`),
`learning-progress` (`-head`, `-title`, `-stats`, `-bar`, `-fill`, `-resume`),
`learning-chapter-footer`, `learning-complete-btn`.

### Effects (`effects.css`)

Pointer-reactive `card`, `metric-card` and `stat-card` surfaces and the
`preloader` family (`preloader-core`, `-ring`, `-orbit`, `-bar`,
`-bar-fill`, `-pct`, `-status`, …).

### Motion classes (`keyframes.css`, `animations.css`)

- Enter/leave: `enter`, `enter-from`, `enter-to`, `leave`, `leave-from`,
  `leave-to` (used by `animate:enter` / `animate:leave`).
- shadcn-style: `animate-in`, `animate-out`, `fade-in`, `fade-out`, `pop-in`,
  `pop-out`, `zoom-in-95`, `zoom-out-95`, `slide-in-from-top|bottom|left|right`,
  `slide-out-to-top|bottom|left|right`.
- Scroll reveal: elements with `animate:onscroll`, `animate:reveal`,
  `animate:repeat`, `reveal`, `data-reveal` or `data-onscroll` start hidden
  once the runtime adds `html.reveal-ready`, and show with `reveal-in`. Values
  `fade-in`, `zoom-in`, `slide-left` and `slide-right` pick the motion. A bare
  `onscroll` attribute is the native inline event handler and is not a reveal
  alias.
- Keyframes: `fade-in`, `fade-out`, `pop-in`, `pop-out`, `zoom-in`, `zoom-out`,
  `slide-in-*`, `slide-out-*`, `accordion-down`, `accordion-up`, `pulse`, `spin`.

## 7. Runtime hooks

KrewireTS reads `data-*` and `animate:*` attributes and sets a few
custom properties for visual effects: `--mx`/`--my` and `--rx`/`--ry` on
pointer-tracked surfaces (`card`, `metric-card`, `stat`, `stat-card`,
`chapter-card`, `learning-guide`, `glow-card`, `[data-fx="spotlight"]`), `--mag-x`/`--mag-y` and `--btn-mx`/`--btn-my` on
magnetic buttons (`btn-primary`, `btn-secondary`, `btn-sso`,
`[data-fx="magnetic"]`), `data-scrolled="true"` on `header.navbar` / `header.top-bar`
after scrolling, `data-pulse` on clicked buttons, and count-up animation for
`data-count`. See [the KrewireTS reference](../../ts/docs/index.md).

## 8. Known divergences

The Deep Carbon-Emerald values above are the source of truth in
`css/src/tokens.css`. These places still carry the previous navy/teal/red
palette and do not match it yet:

- `web/core` `DefaultLightPalette` / `DefaultDarkPalette` (`#0B1F3B`,
  `#00D1C1`, `#FF3B2E`) and the colours in `Theme.TailwindConfigScript`.
- `tui/term` `BrandCyan` (`#00D1C1`) and `BrandAccent` (`#FF3B2E`).
- Fallback values inside `var(--x, …)` in several component styles, and
  `.alert-error`, which is coloured with `--accent` (green in this theme).
- Dark-mode `--pop-border`, `--pop-border-thin`, `--scrollbar-track` and
  `--scrollbar-thumb` (slate values) and the navy-tinted light shadows.
