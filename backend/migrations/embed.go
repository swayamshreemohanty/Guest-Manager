// Package migrations embeds the versioned SQL migrations so each binary
// carries exactly the schema it needs.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
