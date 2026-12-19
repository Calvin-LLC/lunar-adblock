package cdp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func acceptCDPWS(w http.ResponseWriter, r *http.Request, onReq func(context.Context, *websocket.Conn, wsRequest) bool) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	for {
		var req wsRequest
		if err := wsjson.Read(ctx, conn, &req); err != nil {
			return
		}
		if req.ID == 0 {
			continue
		}
		if !onReq(ctx, conn, req) {
			return
		}
	}
}

func TestInspectAndResume_surfacesExceptionDetails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acceptCDPWS(w, r, func(ctx context.Context, conn *websocket.Conn, req wsRequest) bool {
			switch req.Method {
			case "Debugger.enable":
				return wsjson.Write(ctx, conn, map[string]any{"id": req.ID, "result": map[string]any{}}) == nil
			case "Runtime.runIfWaitingForDebugger":
				_ = wsjson.Write(ctx, conn, map[string]any{"id": req.ID, "result": map[string]any{}})
				paused := map[string]any{"method": "Debugger.paused", "params": map[string]any{}}
				return wsjson.Write(ctx, conn, paused) == nil
			case "Runtime.evaluate":
				_ = wsjson.Write(ctx, conn, map[string]any{
					"id": req.ID,
					"result": map[string]any{
						"exceptionDetails": map[string]any{"text": "boom"},
					},
				})
				return false
			default:
				return true
			}
		})
	}))
	t.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/node"
	err := InspectAndResume(wsURL, "throw 1")
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("InspectAndResume error = %v, want boom", err)
	}
}
