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

type testEmptyObject struct{}

type testCDPReply struct {
	ID     int             `json:"id"`
	Result testEmptyObject `json:"result"`
}

type testCDPEvent struct {
	Method string          `json:"method"`
	Params testEmptyObject `json:"params"`
}

type testCDPException struct {
	Text string `json:"text"`
}

type testCDPEvalResult struct {
	ExceptionDetails testCDPException `json:"exceptionDetails"`
}

type testCDPErrorReply struct {
	ID     int               `json:"id"`
	Result testCDPEvalResult `json:"result"`
}

type cdpReqHandler func(context.Context, *websocket.Conn, wsRequest) error

func acceptCDPWS(w http.ResponseWriter, r *http.Request, onReq cdpReqHandler) {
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
		if err := onReq(ctx, conn, req); err != nil {
			return
		}
	}
}

func TestInspectAndResume_surfacesExceptionDetails(t *testing.T) {
	errCh := make(chan error, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acceptCDPWS(w, r, func(ctx context.Context, conn *websocket.Conn, req wsRequest) error {
			switch req.Method {
			case "Debugger.enable":
				return wsjson.Write(ctx, conn, testCDPReply{ID: req.ID})
			case "Runtime.runIfWaitingForDebugger":
				if err := wsjson.Write(ctx, conn, testCDPReply{ID: req.ID}); err != nil {
					errCh <- err
					return err
				}
				return wsjson.Write(ctx, conn, testCDPEvent{Method: "Debugger.paused"})
			case "Runtime.evaluate":
				reply := testCDPErrorReply{
					ID:     req.ID,
					Result: testCDPEvalResult{ExceptionDetails: testCDPException{Text: "boom"}},
				}
				if err := wsjson.Write(ctx, conn, reply); err != nil {
					errCh <- err
				}
				return context.Canceled
			default:
				return nil
			}
		})
	}))
	t.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/node"
	err := InspectAndResume(wsURL, "throw 1")
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("InspectAndResume error = %v, want boom", err)
	}
	close(errCh)
	for werr := range errCh {
		t.Errorf("server write error: %v", werr)
	}
}
