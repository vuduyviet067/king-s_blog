// Package auth will hold transport-level auth helpers shared by modules: session cookie
// handling, CSRF tokens and the admin-only Echo middleware (Phase 2). Credential and
// TOTP logic belongs to the identity module, not here.
package auth
