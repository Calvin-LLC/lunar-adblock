package cdp

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// Client talks to Chromium's remote-debugging HTTP API on host:port.
type Client struct {
	Host string
	Port int

	http *http.Client
}

// NewClient builds a client with short HTTP timeouts (CDP is local).
func NewClient(host string, port int) *Client {
	return &Client{
		Host: host,
		Port: port,
		http: &http.Client{Timeout: 2 * time.Second},
	}
}

func (c *Client) listURL() string {
	return "http://" + net.JoinHostPort(c.Host, fmt.Sprintf("%d", c.Port)) + "/json/list"
}

// ListTargets returns current debugger targets, or an error if CDP is down.
func (c *Client) ListTargets() ([]Target, error) {
	res, err := c.http.Get(c.listURL())
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil, fmt.Errorf("CDP returned HTTP %s", res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var list []Target
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// WaitReady polls until /json/list succeeds or timeout elapses.
func (c *Client) WaitReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := c.ListTargets(); err == nil {
			return nil
		}
		time.Sleep(400 * time.Millisecond)
	}
	return fmt.Errorf("CDP not available on %s:%d within %s", c.Host, c.Port, timeout)
}

// Watch re-injects scripts into every eligible CDP target until Lunar is
// gone. Armed maps stay inside. rootDone may be nil.
func (c *Client) Watch(
	scripts []string,
	logf func(string, ...any),
	poll time.Duration,
	running func() bool,
	rootDone <-chan struct{},
) {
	armed := make([]map[string]bool, len(scripts))
	for i := range armed {
		armed[i] = make(map[string]bool)
	}
	injectAll := func() {
		for i, expression := range scripts {
			c.inject(expression, armed[i], logf)
		}
	}

	rootExited := false
	for {
		select {
		case <-rootDone:
			rootExited = true
		default:
		}

		if !running() {
			// Avoid racing a brief gap between kill and child spawn.
			time.Sleep(2 * time.Second)
			if !running() {
				return
			}
		}

		injectAll()

		if rootExited {
			drainAfterRoot(running, injectAll, poll)
			return
		}

		time.Sleep(poll)
	}
}

// drainAfterRoot gives a lingering process ten more injected polls after the
// root process channel fires, then gives up.
func drainAfterRoot(running func() bool, injectAll func(), poll time.Duration) {
	for i := 0; i < 10; i++ {
		if !running() {
			return
		}
		injectAll()
		time.Sleep(poll)
	}
}

// inject connects to each eligible target over the DevTools WebSocket and
// evaluates expression (typically the ad-kill IIFE).
//
// armed tracks target keys already successfully injected so the first arm
// is the only log line. Re-evaluate always: the page script re-runs nuke()
// so late Overwolf fills and new windows (Mission Control, satellite) stay
// clean.
// Failed targets are NOT marked armed so the next poll retries.
func (c *Client) inject(expression string, armed map[string]bool, logf func(string, ...any)) {
	list, err := c.ListTargets()
	if err != nil {
		return
	}
	for _, t := range list {
		if !t.ShouldInject() {
			continue
		}
		key := t.Key()
		var err error
		if armed[key] {
			err = evaluateCurrent(t.WebSocketDebuggerURL, expression)
		} else {
			err = Evaluate(t.WebSocketDebuggerURL, expression)
		}
		if err != nil {
			if logf != nil && !armed[key] {
				logf("  inject fail [%s] %s: %v", t.Type, t.Label(), err)
			}
			continue
		}
		if !armed[key] {
			if logf != nil {
				logf("  armed [%s] %s", t.Type, t.Label())
			}
			armed[key] = true
		}
	}
}
