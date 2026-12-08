// Package domain defines shipping zones (Phase 4 skeleton).
package domain

import "github.com/vuduyviet067/king-s_blog/backend/internal/platform/money"

// Zone groups provinces that share a flat shipping fee.
type Zone struct {
	Code      string
	Name      string
	Fee       money.VND
	Provinces []string // province codes, e.g. "HN", "HCM"
}

// Address is the subset of a delivery address that affects shipping cost.
type Address struct {
	ProvinceCode string
}
