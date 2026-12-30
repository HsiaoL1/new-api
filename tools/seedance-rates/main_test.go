package main

import (
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSDReelPricing(t *testing.T) {
	for name, p := range plans {
		t.Run(name, func(t *testing.T) {
			expr := expression(p, 7.3)
			for size, r := range map[string]pair{"480p": p.standard, "720p": p.standard, "1080p": p.hd, "4k": p.uhd} {
				if r[0] == 0 {
					continue
				}
				for i, input := range []string{"video", "none"} {
					cost, _, err := billingexpr.RunExprWithRequest(expr, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: map[string]any{"tokens": 40594.0, "resolution": size, "video_input": input}})
					require.NoError(t, err)
					assert.InDelta(t, r[i]*0.95*0.040594, cost*7.3, 1e-10)
				}
			}
		})
	}
}
