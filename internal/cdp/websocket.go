package cdp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	wsDialTimeout   = 15 * time.Second
	wsReadLimitByte = 1 << 20
)

type wsRequest struct {
	ID     int             `json:"id"`
	Method string          `json:"method"`
	Params *evaluateParams `json:"params,omitempty"`
}

type evaluateParams struct {
	Expression    string `json:"expression"`
	ReturnByValue bool   `json:"returnByValue"`
}

type wsResponse struct {
	ID     int             `json:"id"`
	Error  json.RawMessage `json:"error"`
	Result struct {
		ExceptionDetails json.RawMessage `json:"exceptionDetails"`
	} `json:"result"`
}

func InspectAndResume(wsURL, expression string) error {
	ctx, cancel := context.WithTimeout(context.Background(), wsDialTimeout)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(wsReadLimitByte)

	if err := wsjson.Write(ctx, conn, wsRequest{ID: 1, Method: "Debugger.enable"}); err != nil {
		return err
	}
	if err := waitForResult(ctx, conn, 1); err != nil {
		return err
	}
	if err := wsjson.Write(ctx, conn, wsRequest{ID: 2, Method: "Runtime.runIfWaitingForDebugger"}); err != nil {
		return err
	}
	if err := waitForEvent(ctx, conn, "Debugger.paused"); err != nil {
		return err
	}
	if err := wsjson.Write(ctx, conn, wsRequest{
		ID:     3,
		Method: "Runtime.evaluate",
		Params: &evaluateParams{Expression: expression, ReturnByValue: true},
	}); err != nil {
		return err
	}
	if err := waitForResult(ctx, conn, 3); err != nil {
		return err
	}
	if err := wsjson.Write(ctx, conn, wsRequest{ID: 4, Method: "Debugger.resume"}); err != nil {
		return err
	}
	return waitForResult(ctx, conn, 4)
}

func waitForEvent(ctx context.Context, conn *websocket.Conn, wantMethod string) error {
	tag := []byte(`"method"`)
	for {
		_, payload, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		if !bytes.Contains(payload, tag) {
			continue
		}
		var evt struct {
			Method string `json:"method"`
		}
		if json.Unmarshal(payload, &evt) == nil && evt.Method == wantMethod {
			return nil
		}
	}
}

func waitForResult(ctx context.Context, conn *websocket.Conn, wantID int) error {
	idTag := []byte(`"id"`)
	for {
		_, payload, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		if !bytes.Contains(payload, idTag) {
			continue
		}
		var msg wsResponse
		if json.Unmarshal(payload, &msg) != nil || msg.ID != wantID {
			continue
		}
		if len(msg.Error) > 0 && string(msg.Error) != "null" {
			return fmt.Errorf("cdp: %s", string(msg.Error))
		}
		if len(msg.Result.ExceptionDetails) > 0 && string(msg.Result.ExceptionDetails) != "null" {
			return fmt.Errorf("cdp exception: %s", string(msg.Result.ExceptionDetails))
		}
		return nil
	}
}
