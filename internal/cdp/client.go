package cdp

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

type Client struct {
	Host string
	Port int

	http *http.Client
}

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

func (c *Client) ListTargets() ([]Target, error) {
	res, err := c.http.Get(c.listURL())
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		if _, drainErr := io.Copy(io.Discard, res.Body); drainErr != nil {
			return nil, fmt.Errorf("CDP returned HTTP %s (drain body: %w)", res.Status, drainErr)
		}
		return nil, fmt.Errorf("CDP returned HTTP %s", res.Status)
	}
	var list []Target
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		return nil, err
	}
	return list, nil
}

func (c *Client) WaitNodeTarget(timeout time.Duration) (Target, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if t, ok := c.findNodeTarget(); ok {
			return t, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return Target{}, fmt.Errorf("node inspector not available on %s:%d within %s", c.Host, c.Port, timeout)
}

func (c *Client) findNodeTarget() (Target, bool) {
	list, err := c.ListTargets()
	if err != nil {
		return Target{}, false
	}
	for _, t := range list {
		if t.Type == "node" && t.WebSocketDebuggerURL != "" {
			return t, true
		}
	}
	return Target{}, false
}
