// Package migrations embeds the goose SQL migrations into the binary so the
// distroless runtime image can run `api migrate up` without extra tooling.
//
// File naming: NNNNN_<module>_<description>.sql (e.g. 00002_blog_init.sql).
// Never edit a migration that has been applied anywhere; add a new one.
package migrations

import "embed"

// FS holds every *.sql migration in this directory.
//
//go:embed *.sql
var FS embed.FS
