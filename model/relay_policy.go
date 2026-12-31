package model

import (
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	VideoA          = "sd-pilot-a"
	VideoB          = "sd-pilot-b"
	VideoPriceGroup = "Hezta"
)

// RelayPolicy is set only through the admin create/edit handlers. Zero BPS
// preserves existing rates for installations and legacy clients.
type RelayPolicy struct {
	VideoLine   string `json:"video_line" gorm:"type:varchar(24);default:''"`
	DiscountBps int    `json:"discount_bps" gorm:"default:0"`
}

const TextPilot = "sd-pilot-text"

// A text-only key cannot acquire video or asset privileges via this policy.
func (p RelayPolicy) ForGroup(group string) RelayPolicy {
	if group == TextPilot {
		p.VideoLine = ""
	}
	return p
}
func IsVideoLine(s string) bool   { return s == VideoA || s == VideoB }
func IsSeedance(name string) bool { return strings.HasPrefix(name, "doubao-seedance-2.") }
func (p RelayPolicy) Valid() bool {
	return (p.VideoLine == "" || IsVideoLine(p.VideoLine)) && p.DiscountBps >= 0 && p.DiscountBps <= 20000
}
func Policy(c *gin.Context) RelayPolicy {
	if c == nil {
		return RelayPolicy{}
	}
	v, _ := c.Get("relay_policy")
	p, _ := v.(RelayPolicy)
	return p
}
func (p RelayPolicy) Route(group string) string {
	if IsVideoLine(p.VideoLine) {
		return p.VideoLine
	}
	return group
}
func (p RelayPolicy) CustomerGroup(group string) string {
	if p.VideoLine != "" && IsVideoLine(group) {
		return "default"
	}
	return group
}

// Only these six expressions already include 95% of the official price.
// Keep the divisor paired with tools/seedance-rates.
func (p RelayPolicy) Ratio(name string, base float64) float64 {
	if p.DiscountBps == 0 {
		return base
	}
	switch name {
	case "doubao-seedance-2.0", "doubao-seedance-2.0-fast", "doubao-seedance-2.0-mini", "doubao-seedance-2.5", "doubao-seedance-2.5-flash", "doubao-seedance-2.6":
		return base * float64(p.DiscountBps) / 9500
	}
	return base * float64(p.DiscountBps) / 10000
}

// Existing API keys keep their identity and model limits when an operator
// moves an account. Never transfer ownership of assets between providers.
func (p RelayPolicy) TaskGroupAllowed(active, historical string) bool {
	return active == historical || (IsVideoLine(p.VideoLine) && IsVideoLine(historical))
}
