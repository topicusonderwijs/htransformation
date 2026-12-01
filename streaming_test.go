package htransformation_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
	"time"

	plug "github.com/topicusonderwijs/htransformation"
	"github.com/topicusonderwijs/htransformation/pkg/tests/assert"
	"github.com/topicusonderwijs/htransformation/pkg/tests/require"
	"github.com/topicusonderwijs/htransformation/pkg/types"
)

func TestStreamingResponseWithRequestRulesOnly(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})

	t.Cleanup(func() { close(release) })

	receivedRealIP := make(chan string, 1)

	upstream := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		receivedRealIP <- req.Header.Get("X-Real-Ip")

		rw.Header().Set("Content-Type", "text/event-stream")
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write([]byte("retry: 1000\n\n"))
		_ = http.NewResponseController(rw).Flush()

		select {
		case <-release:
		case <-req.Context().Done():
		}
	}))
	t.Cleanup(upstream.Close)

	target, err := url.Parse(upstream.URL)
	require.NoError(t, err)

	cfg := plug.CreateConfig()
	cfg.Rules = []types.Rule{
		{Name: "init", Header: "X-Real-Ip", Type: types.Set, Value: ""},
		{
			Name: "copy", Header: "X-Real-Ip", Type: types.Join,
			HeaderPrefix: "^", Sep: " ", Values: []string{"^Cf-Connecting-Ip"},
		},
	}

	handler, err := plug.New(t.Context(), httputil.NewSingleHostReverseProxy(target), cfg, "streaming")
	require.NoError(t, err)

	proxy := httptest.NewServer(handler)
	t.Cleanup(proxy.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, proxy.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Cf-Connecting-Ip", "203.0.113.7")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("no response headers while the stream is open: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	require.NoError(t, err)
	assert.Equal(t, "retry: 1000\n", line)
	assert.Equal(t, "203.0.113.7", <-receivedRealIP)
}
