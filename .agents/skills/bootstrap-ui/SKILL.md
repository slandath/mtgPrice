---
name: bootstrap-ui
description: Required before designing a page or changing any template, CSS or page JavaScript in this Bootstrap 5.3 app, and before handing off a UI change. Picks the Bootstrap component for each interaction (accordion, collapse, modal, toast, dropdown, tabs, list group, form validation…), allows JavaScript, but never where CSS or a Bootstrap component already does the job.
---

# Bootstrap UI: component-first

**Status:** Final (owner request, 2026-12-30; JavaScript rule revised the same day)

This app's UI is built from Bootstrap 5.3 components, with CSS before JavaScript. Use what Bootstrap already provides, and don't write JavaScript for anything CSS can do. Load this skill before designing a page or touching templates, CSS or page JavaScript, and again before handoff for the component check.

## The rules

1. **Start from the component catalogue, not from bare HTML.** For every element on the page that shows, hides, groups, navigates, confirms, notifies or loads, pick the matching Bootstrap 5.3 component first (table below). Use plain HTML or custom CSS only when no component fits, and say why in the PR.
2. **Bootstrap's own JavaScript is allowed and expected.** Bootstrap's ESM entry (`import … from 'bootstrap'`) is imported in `resources/js/main.js` on every page, with `@popperjs/core` pinned as its peer dependency. Drive components through their documented `data-bs-*` attributes. Some docs call for a few lines of JavaScript: tooltip, popover and toast initialization, or a documented event pattern such as the modal's "Varying modal content" (`show.bs.modal` plus `relatedTarget`). Copy those patterns as they are.
3. **Never use JavaScript where CSS can do the job.** If Bootstrap's classes and utilities, or plain CSS, can produce the look or behavior, use CSS. See "CSS before JavaScript" below for the usual cases.
4. **Don't rebuild a Bootstrap component in JavaScript.** That covers show/hide and open/close state, menus, dialogs and confirmations, tabs, notifications, tooltips, focus trapping, scroll tracking, theme switching, and validation styling. Use the component.
5. **Otherwise, JavaScript is fine.** Some behavior neither CSS nor a Bootstrap component can provide: fetching data, live search, client-side checks across fields, wiring up a Bootstrap component's API. Write it. Keep it small, and keep it next to (or in the file for) the markup it drives. In the PR's component list, say what it does and why CSS or a component couldn't. No owner sign-off is needed.
6. **Specs name components; they don't limit them.** A spec listing the components a page uses today is not an allowlist. Any Bootstrap 5.3 component is available. If a spec explicitly requires a non-Bootstrap stand-in (for example a native `<details>`), raise it with the owner. Don't build the stand-in, and don't quietly override the spec.

## Pick the component

| The page needs… | Use | Not |
|---|---|---|
| One show/hide region | Collapse (`data-bs-toggle="collapse"`) | `<details>`, JS toggling `style.display` or `hidden` |
| Several expandable sections, or a panel that looks like one | Accordion (`.accordion`, with `data-bs-parent` when only one may be open) | `<details>` styled as cards |
| A confirmation before a destructive action | Modal (with a static backdrop for destructive actions) | `window.confirm()` |
| A transient "done" or "failed" message after an action | Toast, or a dismissible Alert on the next page | `window.alert()`, custom banners |
| A persistent page-level status | Alert with `role="status"` or `role="alert"` | Bare `<p>` messages |
| Menu of actions or links | Dropdown | Hand-built popup menus |
| Side navigation or a drawer | Offcanvas | Custom slide-in panels |
| Switching between views on one page | Nav tabs or pills with tab panes (`data-bs-toggle="tab"`) | Several pages, or JS swapping `display` |
| A list of records with actions | List group (`.list-group-item-action`), or a Table for columnar data | Unstyled `<ul>`, `div` grids |
| A summary block or record | Card | Bordered `div`s with custom CSS |
| Status or count labels | Badge | Custom pills |
| Loading or pending state | Spinner, Placeholder (`.placeholder-glow`) | Custom CSS animations |
| Task progress | Progress | Hand-drawn bars |
| Hint on an icon-only control | Tooltip (`data-bs-toggle="tooltip"` plus init), with matching `aria-label` | `title=""` only |
| Extra detail on demand | Popover | Custom hover boxes |
| Paged lists | Pagination | Bare prev/next links |
| Where am I | Breadcrumb, with `aria-current="page"` on the active nav link | Plain text trails |
| Grouped or toggle buttons | Button group; checkbox or radio toggle buttons (`.btn-check`) | Custom segmented controls |
| Form fields, errors, help | Form controls, `.form-select`, `.form-check`/`.form-switch`, input groups, floating labels, validation feedback (`.is-invalid` plus `.invalid-feedback`) | `alert()` for validation, custom error spans |
| Layout and spacing | Grid, stacks (`.vstack`/`.hstack`), spacing, display and flex utilities | New CSS rules for margin, padding or flex |
| Colors | Theme colors and `--bs-*` CSS variables | Hard-coded hex values in CSS |

Native elements aren't banned. A real `<button>`, `<a>`, `<table>` and `<form>` are what Bootstrap's components are built on. What's ruled out is using native or hand-built widgets in place of the Bootstrap component for the same job.

## CSS before JavaScript

| Want | Use CSS | Not JavaScript |
|---|---|---|
| Hover, focus, active or disabled styling | `:hover`, `:focus-visible`, `:active`, `:disabled`, Bootstrap's state classes | `mouseenter`/`mouseleave` or `focus` handlers |
| Show or hide by screen size | Display utilities (`.d-none .d-md-block`), media queries | `resize` listeners |
| Style from a control's state | `:checked`, `:user-invalid`, `:has()`, `.btn-check` toggles | `change` listeners toggling classes |
| Style a component's open or closed state | The `[aria-expanded]`, `.collapsed` and `.show` that Bootstrap already sets | Extra class toggling |
| Transitions, animations, rotating chevrons | `transition`, `@keyframes`, guarded by `prefers-reduced-motion` | JS animation or timers |
| Sticky headers and columns | `.sticky-top`, `position: sticky` | `scroll` listeners |
| Truncation, wrapping, aspect ratios | `.text-truncate`, `.text-wrap`, `.ratio` | Measuring elements in JS |
| Layout, equal heights, centering, spacing | Grid, flex, stacks, `.h-100`, spacing utilities | Computing sizes or positions |
| Smooth scrolling to an anchor | `scroll-behavior` (Bootstrap's reboot already sets it) | `scrollTo` click handlers |
| Light and dark colors | `data-bs-theme` with `--bs-*` variables | Setting colors in JS |
| Any fixed look | A class | `element.style.*` assignments |

## Version and docs

- This app is on **Bootstrap 5.3** (exact version under "This project"). Always read docs at `https://getbootstrap.com/docs/5.3/…`. The site root and `https://getbootstrap.com/llms.txt` now serve **Bootstrap 6**, which renames classes and changes the JavaScript. Don't use v6 features, and don't use the official `twbs/bootstrap` skills, which target v6 and cover authoring Bootstrap itself.
- Useful pages: [Components](https://getbootstrap.com/docs/5.3/components/accordion/) (sidebar lists every component), [JavaScript](https://getbootstrap.com/docs/5.3/getting-started/javascript/) (data API, events, `getOrCreateInstance`), [Forms](https://getbootstrap.com/docs/5.3/forms/overview/), [Validation](https://getbootstrap.com/docs/5.3/forms/validation/), [Utilities](https://getbootstrap.com/docs/5.3/utilities/api/), [Color modes](https://getbootstrap.com/docs/5.3/customize/color-modes/), [Accessibility](https://getbootstrap.com/docs/5.3/getting-started/accessibility/).
- Detailed patterns and copyable markup: the vendored skills `.agents/skills/bootstrap-components/` and `.agents/skills/bootstrap-forms/` (see `.agents/skills/SOURCE.md`). Their examples load Bootstrap from a CDN; never copy those tags here.

## Before handoff: the component check

1. Scan the diff for stand-ins:

   ```sh
   git diff origin/main -- <template and CSS paths below> | grep -nE '^\+.*(<details|<summary|alert\(|confirm\(|prompt\(|<script|style=|addEventListener|classList|\.hidden)'
   ```

2. In the PR body, add a **Bootstrap components** section. List each UI element you added or changed and the component it uses, or "plain HTML because …". Every hit from step 1 needs a line.
3. For every new script, the list says what it does and why CSS or a Bootstrap component couldn't. A script that only changes how something looks (inline styles, class toggles for hover, visibility or layout) should be CSS instead (rule 3). One that re-creates a component should be that component (rule 4).
4. Then run the project's visual check (screenshots) as usual.

## This project (mtgPrice)

- **Version and wiring:** Bootstrap 5.3.9 and Bootstrap Icons 1.13.2 from npm (exact pins in `package.json`), bundled by Vite Plus. `resources/css/app.css` imports both stylesheets and holds the theme variables. `resources/js/main.js` imports from `'bootstrap'` (the ESM entry, per Bootstrap's Vite guide), and `@popperjs/core` is pinned to match Bootstrap's peer range. `resources/views/layout.html` loads both through `{{vite "resources/css/app.css" "resources/js/main.js"}}`. Data-attribute components work with nothing more.
- **Where things go:** templates in `resources/views/**`, CSS in `resources/css/app.css`, any documented Bootstrap initialization (tooltips, popovers, toasts) in `resources/js/main.js`. Bootstrap is imported as a module, so there is no global `window.bootstrap`. Take what you initialize as a named import from that entry in `main.js` (`Tooltip`, `Toast`, `Popover`), and confirm in the browser that it runs. Paths for the component check: `resources/views resources/css resources/js`.
- **Theme:** change colors only through Bootstrap theme variables (the `--bs-primary` family, emerald `#065f46`). No `!important`, no hand-written color overrides (`specs/mobile-browse-fixes.md`, decision 6). Hex values appear in `app.css` only as values of the `--bs-*` theme variables (declared on `:root, [data-bs-theme='light']`); derive shades with `color-mix()` from those variables. The one exception is the Discord brand button, `.btn-discord` (`specs/bootstrap-component-pass.md`, decisions 4 and 18).
- **Charts** are server-rendered gonum/plot SVG. `specs/dashboard.md` keeps JavaScript chart libraries as a fallback only.
- **Known stand-ins to replace when the view is next touched:** none.
- **Visual check:** after the component check, load `ui-verification` (screenshots at desktop and ~390px).
