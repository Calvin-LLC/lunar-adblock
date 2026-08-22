package cdp

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeCDP serves /json/list backed by a mutable target list and accepts the
// DevTools WebSocket upgrade on /devtools/*, echoing every CDP request id
// with an empty success result. No real Chrome involved.
type fakeCDP struct {
	mu      sync.Mutex
	targets []Target
	server  *httptest.Server
}

func newFakeCDP(t *testing.T) *fakeCDP {
	f := &fakeCDP{}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeCDP) handle(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/devtools/") {
		f.serveWS(w, r)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	b, err := json.Marshal(f.targets)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(b)
}

// serveWS performs the RFC 6455 handshake, hijacks the connection, then
// replies {"id":N,"result":{}} to every incoming text frame.
func (f *fakeCDP) serveWS(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" || r.Header.Get("Upgrade") != "websocket" {
		http.Error(w, "not a websocket", http.StatusBadRequest)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "no hijack", http.StatusInternalServerError)
		return
	}
	accept := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	w.Header().Set("Sec-WebSocket-Accept", base64.StdEncoding.EncodeToString(accept[:]))
	w.Header().Set("Upgrade", "websocket")
	w.Header().Set("Connection", "Upgrade")
	w.WriteHeader(http.StatusSwitchingProtocols)

	conn, buf, err := hj.Hijack()
	if err != nil {
		return
	}
	defer conn.Close()

	var data []byte
	tmp := make([]byte, 4096)
	for {
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		n, rerr := buf.Read(tmp)
		if n > 0 {
			data = append(data, tmp[:n]...)
		}
		for {
			payload, consumed, perr := readServerFrame(data)
			if perr != nil || consumed == 0 {
				break
			}
			data = data[consumed:]
			var msg struct {
				ID int `json:"id"`
			}
			if json.Unmarshal(payload, &msg) != nil || msg.ID == 0 {
				continue
			}
			resp, _ := json.Marshal(map[string]any{"id": msg.ID, "result": map[string]any{}})
			if werr := writeServerFrame(conn, resp); werr != nil {
				return
			}
		}
		if rerr != nil {
			return
		}
	}
}

// writeServerFrame writes an unmasked text frame (server->client direction).
func writeServerFrame(w interface{ Write([]byte) (int, error) }, payload []byte) error {
	var hdr []byte
	switch n := len(payload); {
	case n < 126:
		hdr = []byte{0x81, byte(n)}
	case n < 65536:
		hdr = []byte{0x81, 126, byte(n >> 8), byte(n)}
	default:
		hdr = []byte{0x81, 127, 0, 0, 0, 0, byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)}
	}
	_, err := w.Write(append(hdr, payload...))
	return err
}

func (f *fakeCDP) set(targets ...Target) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.targets = targets
}

// page builds an eligible page target whose WS URL points at the fake server.
func (f *fakeCDP) page(id string) Target {
	ws := "ws" + strings.TrimPrefix(f.server.URL, "http")
	return Target{
		ID:                   id,
		Type:                 "page",
		URL:                  "file:///main.html",
		Title:                "Lunar " + id,
		WebSocketDebuggerURL: ws + "/devtools/page/" + id,
	}
}

func (f *fakeCDP) client(t *testing.T) *Client {
	host, port, err := net.SplitHostPort(f.server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var portNumber int
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	return NewClient(host, portNumber)
}

// TestWatch_armsInternallyOncePerTarget proves armed state never leaks back
// to the caller: Watch takes no maps, so if injection bookkeeping were still
// caller-owned this could not compile. Behaviorally, a brand-new target that
// appears mid-watch arms exactly once, and existing targets are never
// re-armed across polls even though their scripts keep being evaluated.
func TestWatch_armsInternallyOncePerTarget(t *testing.T) {
	f := newFakeCDP(t)
	f.set(f.page("a"))
	client := f.client(t)

	var mu sync.Mutex
	var logs []string
	stillRunning := true

	done := make(chan struct{})
	go func() {
		defer close(done)
		client.Watch(
			[]string{"window.__adblock = true"},
			func(format string, args ...any) {
				mu.Lock()
				defer mu.Unlock()
				logs = append(logs, fmt.Sprintf(format, args...))
			},
			time.Millisecond,
			func() bool {
				mu.Lock()
				defer mu.Unlock()
				return stillRunning
			},
			nil,
		)
	}()

	waitForArms := func(n int) bool {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			count := 0
			for _, l := range logs {
				if strings.HasPrefix(l, "armed ") || strings.Contains(l, "armed [") {
					count++
				}
			}
			mu.Unlock()
			if count >= n {
				return true
			}
			time.Sleep(time.Millisecond)
		}
		return false
	}
	if !waitForArms(1) {
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("first target never armed; logs: %q", logs)
	}

	// Introduce a second target mid-watch; it must arm once while "a" stays quiet.
	f.set(f.page("a"), f.page("b"))
	if !waitForArms(2) {
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("second target never armed; logs: %q", logs)
	}

	// Several more polls must not re-arm either target.
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	stillRunning = false
	mu.Unlock()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Watch did not exit after running() went false")
	}

	mu.Lock()
	defer mu.Unlock()
	arms := 0
	for _, l := range logs {
		if strings.Contains(l, "armed [") {
			arms++
		}
	}
	if arms != 2 {
		t.Errorf("got %d armed log lines after extra polls, want exactly 2 (re-arm spam means armed state leaked): %q", arms, logs)
	}
}

// TestWatch_exitsEvenIfProcessLingers covers the rootDone path: once the
// root process channel fires, Watch gives stragglers bounded polls and then
// returns without requiring running() to ever go false.
func TestWatch_exitsEvenIfProcessLingers(t *testing.T) {
	f := newFakeCDP(t)
	f.set(f.page("a"))
	client := f.client(t)

	rootDone := make(chan struct{})
	close(rootDone)

	done := make(chan struct{})
	go func() {
		defer close(done)
		client.Watch([]string{"1"}, nil, time.Millisecond,
			func() bool { return true }, // process "never" dies
			rootDone)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Watch did not return after rootDone with a lingering process")
	}
}
