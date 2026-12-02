---
name: worldline-tui-screenshot
description: >-
  Captures real-app PNG screenshots of the Worldline Bubble Tea TUI across locales (en/ru)
  and terminal viewports (120x36, 100x30, 80x24) and visually inspects every image before UI sign-off.
---

# Worldline TUI Visual Screenshot & Inspection QA

Use this skill on every TUI iteration (Commits 8, 9, 12, 13, 14) and whenever changing terminal layouts, styles, sparklines, modals, or Russian copy.

## Capture Pipeline

1. **Headless Real-App Screenshots (`make shots`)**:
   - Runs `tools/tuishot` driving the real `internal/tui.Model` with true-color ANSI output (`termenv.TrueColor`) through scripted journeys:
     - `01_dossier` (Coming-of-Age Dossier)
     - `02_desk` (Desk Command Center + Last-Turn Delta Strip + Opportunities)
     - `03_markets` (Markets + 8-level Sparklines + Assets/Debt)
     - `04_preview_modal` (3-part Action Preview modal)
     - `05_interrupt_lock` (PendingInterrupt modal with dimmed Opportunities)
     - `06_world_timelines` (World Macro + Timeline Fork / 2-Branch Diff)
     - `07_inspect_or_palette` (`[i]` Inspect Drawer / `/` Command Palette in v0.1b)
   - Captures matrix across `en` and `ru` locales and `120x36`, `100x30` (plus `80x24` from Commit 13), rasterizing ANSI -> SVG -> PNG via `/usr/bin/convert`.
2. **Optional Live Desktop Capture**:
   - When verifying in an interactive KDE Plasma terminal, capture via `spectacle -b -n -o <path>.png`.

## Mandatory Visual Inspection Gate

Open **every** generated PNG with `read_file` and verify:
- Zero horizontal line wrap or broken box-drawing corners (`┌┐└┘│─`).
- Zero Cyrillic truncation bugs, mojibake (`U+FFFD`), or raw `{{.` template tags.
- Readable contrast on both dark and light themes (`AdaptiveColor`), clear `HP`/`Stress` bar separation, crisp 8-level sparklines (`▁▂▃▄▅▆▇█`).
- Modals center cleanly and visibly dim/lock background interactive elements.

Never mark a UI commit complete until visual inspection passes with zero defects.
