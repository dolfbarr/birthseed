#!/usr/bin/env bash
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/birthseed"

if [[ -t 0 && -t 1 ]]; then
  exec "$DIR/birthseed" --data-dir "$DATA_DIR" "$@"
fi

if [[ -x "$DIR/runtime/alacritty" ]]; then
  exec "$DIR/runtime/alacritty" --config-file "$DIR/runtime/alacritty.toml" -e "$DIR/birthseed" --data-dir "$DATA_DIR" "$@"
fi

exec "$DIR/birthseed" --data-dir "$DATA_DIR" "$@"
