package model

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestAccountVideoPolicy(t *testing.T) {
	p := RelayPolicy{VideoLine: VideoA, DiscountBps: 9000}
	require.True(t, p.Valid())
	require.Equal(t, VideoA, p.Route(VideoB))
	require.Equal(t, "default", p.CustomerGroup(VideoB))
	require.InDelta(t, 0.9, 0.95*p.Ratio("doubao-seedance-2.0", 1), 1e-10)
	require.InDelta(t, 0.9, p.Ratio("chat", 1), 1e-10)
	require.Equal(t, 1.0, (RelayPolicy{}).Ratio("doubao-seedance-2.5", 1))
	require.False(t, (RelayPolicy{VideoLine: "vip"}).Valid())
	require.False(t, (RelayPolicy{DiscountBps: 20001}).Valid())
	require.False(t, (RelayPolicy{DiscountBps: -1}).Valid())
}
