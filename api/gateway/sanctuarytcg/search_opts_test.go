package sanctuarytcg

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_base44OutboundOpts_pinsDedicatedProxy1Fallback(t *testing.T) {
	t.Setenv("DEDICATED_PROXY_1", "1.2.3.4|8080|user|pass")

	opts := base44OutboundOpts()
	require.Equal(t, "http://user:pass@1.2.3.4:8080", opts.DedicatedFallbackProxyURL)
}

func Test_base44OutboundOpts_withoutDedicatedProxy1(t *testing.T) {
	t.Setenv("DEDICATED_PROXY_1", "")

	opts := base44OutboundOpts()
	require.Empty(t, opts.DedicatedFallbackProxyURL)
}