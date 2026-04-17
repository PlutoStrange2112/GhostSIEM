//go:build !prod

package static

import "embed"

// FS is empty in dev mode; the frontend is served by the Vite dev server.
var FS embed.FS
