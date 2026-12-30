package assetgw

import (
	"context"
	"sync"
	"time"
)

// aiccCall records one upstream AICC HTTP attempt: the Action it carried, the
// resource it targeted, what the upstream called the request, how long it took,
// and whether it failed. The gateway emits one log line per record so a
// customer-facing RequestId can be traced to the upstream 移动云 requestId.
type aiccCall struct {
	Action     string
	ResourceID string
	RequestID  string
	TraceID    string
	HTTPStatus int
	Latency    time.Duration
	Attempt    int
	Err        string
}

// aiccTrace collects the upstream calls made while serving one gateway request.
// The zero value is usable; callers install it with withAICCTrace.
type aiccTrace struct {
	mu    sync.Mutex
	calls []aiccCall
}

type aiccTraceKey struct{}

func withAICCTrace(ctx context.Context, t *aiccTrace) context.Context {
	return context.WithValue(ctx, aiccTraceKey{}, t)
}

// aiccTraceFrom returns the installed trace, or nil when the caller is not a
// gateway request (background pruner, migrator, admin sync). Recording on a nil
// trace is a no-op, so those paths keep their previous behaviour.
func aiccTraceFrom(ctx context.Context) *aiccTrace {
	if ctx == nil {
		return nil
	}
	t, _ := ctx.Value(aiccTraceKey{}).(*aiccTrace)
	return t
}

func (t *aiccTrace) record(c aiccCall) {
	if t == nil {
		return
	}
	t.mu.Lock()
	t.calls = append(t.calls, c)
	t.mu.Unlock()
}

func (t *aiccTrace) snapshot() []aiccCall {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]aiccCall, len(t.calls))
	copy(out, t.calls)
	return out
}

// lastRequestID returns the upstream requestId of the most recent attempt that
// reported one. Retries overwrite earlier attempts, which is what support needs:
// the call that actually decided the outcome.
func (t *aiccTrace) lastRequestID() string {
	if t == nil {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := len(t.calls) - 1; i >= 0; i-- {
		if t.calls[i].RequestID != "" {
			return t.calls[i].RequestID
		}
	}
	return ""
}
