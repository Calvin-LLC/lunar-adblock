package cdp

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serverHostPort(t *testing.T, server *httptest.Server) (string, int) {
	t.Helper()
	host, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var portNumber int
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	return host, portNumber
}

func TestListTargets_rejectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)

	host, port := serverHostPort(t, server)
	if _, err := NewClient(host, port).ListTargets(); err == nil {
		t.Fatal("ListTargets() accepted an HTTP error response")
	}
}

func TestListTargets_decodesTargets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		body := `[{"id":"one","type":"page","url":"file:///main.html",` +
			`"webSocketDebuggerUrl":"ws://127.0.0.1/devtools/page/one"}]`
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write targets response: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	host, port := serverHostPort(t, server)
	targets, err := NewClient(host, port).ListTargets()
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 || targets[0].ID != "one" {
		t.Fatalf("unexpected targets: %#v", targets)
	}
}
