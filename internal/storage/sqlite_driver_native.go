//go:build !js

package storage

import (
	_ "modernc.org/sqlite" // Pure-Go SQLite driver (zero CGO, excluded from js/wasm stateless demo builds)
)
