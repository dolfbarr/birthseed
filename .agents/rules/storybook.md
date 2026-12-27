---
trigger: always_on
description: Enforce 100% Storybook component catalog usage, reuse, and maintenance for all Birthseed WebUI and Desktop UI work.
---

## Birthseed Storybook Component Catalog Rule

The live component catalog lives in `storybook/` (`@storybook/html-vite`, rendering directly from `internal/webui/assets/styles.css`, `icons.svg`, `design/tokens.json`, and `internal/webui/assets/js/{ui_kit,render_*}.js`).

### Mandatory Rules for Every UI Change
1. **Inspect Before Building:** Before creating any new control, card, KPI, modal, chart, or domain panel, inspect `storybook/stories/` (or run `make storybook`) to reuse existing `ui_kit.js` primitives and `render_viz.js` builders. Never duplicate markup or hand-roll divergent controls.
2. **100% Export Coverage:** Every exported function in `internal/webui/assets/js/{ui_kit,render_viz,render_hud,render_panels,render_money,render_profile,render_capital,render_power,render_launch,render_tools,render_center}.js` MUST have a corresponding story under `storybook/stories/**/*.stories.js` with `tags: ['autodocs']`.
3. **Update Stories in the Same PR:** Whenever you add a new UI component, change props/HTML structure, add an icon to `icons.svg`, or modify theme tokens in `design/tokens.json` / `styles.css`, update or add the corresponding `.stories.js` file in the same commit/PR—including EN + RU states, Light + Obsidian Dark theme compatibility, and edge/error/locked states.
4. **Mandatory Verification Gate:** Before finishing any UI task, run:
   - `node scripts/check_storybook_coverage.mjs` (must report `100.0%` PASS)
   - `make storybook-build` (static build must succeed with 0 errors)
   - `node scripts/check_design_system.mjs` (must report `0` violations)
