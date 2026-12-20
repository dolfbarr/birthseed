#!/usr/bin/env python3
"""Render SteamPipe VDF templates and enforce safety invariants (never SetLive public)."""

import argparse
from pathlib import Path
from string import Template


def validate_braces(text: str, name: str) -> None:
    depth = 0
    for ch in text:
        if ch == "{":
            depth += 1
        elif ch == "}":
            depth -= 1
            if depth < 0:
                raise SystemExit(f"unbalanced closing brace in {name}")
    if depth != 0:
        raise SystemExit(f"unbalanced braces in {name}: depth={depth}")


def main() -> None:
    p = argparse.ArgumentParser()
    p.add_argument("--version", required=True)
    p.add_argument("--app-id", default="0")
    p.add_argument("--depot-win", default="1")
    p.add_argument("--depot-linux", default="2")
    p.add_argument("--depot-macos", default="3")
    p.add_argument("--branch", default="staging")
    p.add_argument("--preview", default="1")
    p.add_argument("--content-root", default="./staged")
    p.add_argument("--build-output", default="./output")
    p.add_argument("--out-dir", required=True, type=Path)
    args = p.parse_args()

    if args.branch.strip().lower() in {"public", "default"}:
        raise SystemExit("CI SteamPipe publishing must target staging/beta, never public")

    tmpl_dir = Path(__file__).resolve().parent
    args.out_dir.mkdir(parents=True, exist_ok=True)
    mapping = {
        "VERSION": args.version.lstrip("v"),
        "STEAM_APP_ID": args.app_id,
        "STEAM_DEPOT_WIN": args.depot_win,
        "STEAM_DEPOT_LINUX": args.depot_linux,
        "STEAM_DEPOT_MACOS": args.depot_macos,
        "STEAM_BRANCH": args.branch,
        "STEAM_PREVIEW": args.preview,
        "CONTENT_ROOT": args.content_root,
        "BUILD_OUTPUT": args.build_output,
    }
    for tmpl_name in [
        "app_build.vdf.tmpl",
        "depot_build_windows.vdf.tmpl",
        "depot_build_linux.vdf.tmpl",
        "depot_build_macos.vdf.tmpl",
    ]:
        raw = (tmpl_dir / tmpl_name).read_text(encoding="utf-8")
        rendered = Template(raw).substitute(mapping)
        out_name = tmpl_name.removesuffix(".tmpl")
        validate_braces(rendered, out_name)
        (args.out_dir / out_name).write_text(rendered, encoding="utf-8")


if __name__ == "__main__":
    main()
