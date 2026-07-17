package cdp

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// Evaluate opens a DevTools WebSocket to wsURL and runs a Runtime.evaluate of
// expression. It also registers Page.addScriptToEvaluateOnNewDocument so
// future navigations in that target pick up the script without a re-poll.
//
// Implemented with the standard library only (no gorilla/websocket) so the
// binary stays dependency-free and easy to audit.
func Evaluate(wsURL, expression string) error {
	host, path, err := parseWSURL(wsURL)
	if err != nil {
		return err
	}

	conn, err := net.DialTimeout("tcp", host, 3*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))

	if err := wsUpgrade(conn, host, path); err != nil {
		return err
	}

	// Best-effort enable + sticky inject; evaluate is the one we wait on (id=4).
	_ = wsSendJSON(conn, 1, "Page.enable", nil)
	_ = wsSendJSON(conn, 2, "Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": expression,
	})
	_ = wsSendJSON(conn, 3, "Runtime.enable", nil)
	if err := wsSendJSON(conn, 4, "Runtime.evaluate", map[string]any{
		"expression":    expression,
		"returnByValue": true,
	}); err != nil {
		return err
	}

	return waitForResult(conn, 4, 10*time.Second)
}

func parseWSURL(wsURL string) (host, path string, err error) {
	u := strings.TrimPrefix(wsURL, "ws://")
	u = strings.TrimPrefix(u, "wss://")
	parts := strings.SplitN(u, "/", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid websocket url")
	}
	return parts[0], "/" + parts[1], nil
}

// wsUpgrade performs the HTTP/1.1 WebSocket handshake.
func wsUpgrade(conn net.Conn, host, path string) error {
	key := make([]byte, 16)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	secKey := base64.StdEncoding.EncodeToString(key)

	req := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		path, host, secKey,
	)
	if _, err := conn.Write([]byte(req)); err != nil {
		return err
	}

	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		return err
	}
	head := string(buf[:n])
	// Chromium responds with "HTTP/1.1 101 ..."
	if !strings.Contains(head, " 101 ") {
		return fmt.Errorf("websocket upgrade failed")
	}
	return nil
}

func wsSendJSON(conn net.Conn, id int, method string, params any) error {
	msg := map[string]any{"id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return writeClientFrame(conn, payload)
}

// writeClientFrame writes a masked text frame (clients must mask per RFC 6455).
func writeClientFrame(w io.Writer, payload []byte) error {
	mask := make([]byte, 4)
	if _, err := rand.Read(mask); err != nil {
		return err
	}
	length := len(payload)

	var hdr []byte
	switch {
	case length < 126:
		hdr = make([]byte, 2+4)
		hdr[0] = 0x81 // FIN + text
		hdr[1] = 0x80 | byte(length)
		copy(hdr[2:], mask)
	case length < 65536:
		hdr = make([]byte, 4+4)
		hdr[0] = 0x81
		hdr[1] = 0x80 | 126
		binary.BigEndian.PutUint16(hdr[2:], uint16(length))
		copy(hdr[4:], mask)
	default:
		hdr = make([]byte, 10+4)
		hdr[0] = 0x81
		hdr[1] = 0x80 | 127
		binary.BigEndian.PutUint64(hdr[2:], uint64(length))
		copy(hdr[10:], mask)
	}

	masked := make([]byte, length)
	for i := 0; i < length; i++ {
		masked[i] = payload[i] ^ mask[i%4]
	}
	_, err := w.Write(append(hdr, masked...))
	return err
}

// readServerFrame parses one unmasked server→client frame from buf.
// consumed==0 means need more bytes.
func readServerFrame(buf []byte) (payload []byte, consumed int, err error) {
	if len(buf) < 2 {
		return nil, 0, nil
	}
	b1 := buf[1]
	masked := b1&0x80 != 0
	length := int(b1 & 0x7f)
	off := 2

	switch length {
	case 126:
		if len(buf) < 4 {
			return nil, 0, nil
		}
		length = int(binary.BigEndian.Uint16(buf[2:4]))
		off = 4
	case 127:
		if len(buf) < 10 {
			return nil, 0, nil
		}
		length = int(binary.BigEndian.Uint64(buf[2:10]))
		off = 10
	}

	if masked {
		if len(buf) < off+4+length {
			return nil, 0, nil
		}
		mask := buf[off : off+4]
		off += 4
		payload = make([]byte, length)
		for i := 0; i < length; i++ {
			payload[i] = buf[off+i] ^ mask[i%4]
		}
	} else {
		if len(buf) < off+length {
			return nil, 0, nil
		}
		payload = make([]byte, length)
		copy(payload, buf[off:off+length])
	}
	return payload, off + length, nil
}

func waitForResult(conn net.Conn, wantID int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var data []byte
	tmp := make([]byte, 8192)

	for time.Now().Before(deadline) {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := conn.Read(tmp)
		if n > 0 {
			data = append(data, tmp[:n]...)
		}

		for {
			payload, consumed, ferr := readServerFrame(data)
			if ferr != nil {
				return ferr
			}
			if consumed == 0 {
				break
			}
			data = data[consumed:]

			var msg struct {
				ID    int             `json:"id"`
				Error json.RawMessage `json:"error"`
			}
			if json.Unmarshal(payload, &msg) != nil {
				continue
			}
			if msg.ID == wantID {
				if len(msg.Error) > 0 && string(msg.Error) != "null" {
					return fmt.Errorf("cdp: %s", string(msg.Error))
				}
				return nil
			}
		}

		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return err
		}
	}
	return fmt.Errorf("timeout waiting for CDP result id=%d", wantID)
}
