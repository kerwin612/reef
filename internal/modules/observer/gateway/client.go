package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Client is a persistent WebSocket client for the OpenClaw Gateway.
type Client struct {
	mu       sync.Mutex
	url      string
	token    string
	password string
	conn     *websocket.Conn
	cursor   string // tracks last log cursor for incremental tail
}

// NewClient creates a gateway client. Use IsConfigured to check before calling
// any RPC methods.
func NewClient(url, token, password string) *Client {
	return &Client{
		url:      url,
		token:    token,
		password: password,
	}
}

// IsConfigured returns true when a gateway URL has been provided.
func (c *Client) IsConfigured() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.url != ""
}

// UpdateConfig replaces the connection parameters and closes any existing
// connection so the next RPC will reconnect.
func (c *Client) UpdateConfig(url, token, password string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.url = url
	c.token = token
	c.password = password
	c.closeUnlocked()
}

// Close shuts down the underlying WebSocket connection.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeUnlocked()
}

func (c *Client) closeUnlocked() {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
	}
}

// CheckHealth sends a health RPC and returns the result.
func (c *Client) CheckHealth() (*HealthResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	conn, err := c.getOrConnect()
	if err != nil {
		return nil, err
	}

	raw, err := c.rpc(conn, "health", nil, 5*time.Second)
	if err != nil {
		// reconnect once and retry
		c.closeUnlocked()
		conn, err = c.getOrConnect()
		if err != nil {
			return nil, err
		}
		raw, err = c.rpc(conn, "health", nil, 5*time.Second)
		if err != nil {
			return nil, err
		}
	}

	var result HealthResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("decode health response: %w", err)
	}
	return &result, nil
}

// TailLogs fetches recent log entries. It tracks a cursor internally so
// successive calls return only new entries.
func (c *Client) TailLogs(limit int) (*TailResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	conn, err := c.getOrConnect()
	if err != nil {
		return nil, err
	}

	params := map[string]any{
		"limit": limit,
	}
	if c.cursor != "" {
		params["cursor"] = c.cursor
	}

	raw, err := c.rpc(conn, "logs.tail", params, 5*time.Second)
	if err != nil {
		// reconnect once and retry
		c.closeUnlocked()
		conn, err = c.getOrConnect()
		if err != nil {
			return nil, err
		}
		raw, err = c.rpc(conn, "logs.tail", params, 5*time.Second)
		if err != nil {
			return nil, err
		}
	}

	var result TailResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("decode logs response: %w", err)
	}
	if result.Cursor != "" {
		c.cursor = result.Cursor
	}
	return &result, nil
}

// KillSession sends a kill RPC for the given session key.
func (c *Client) KillSession(sessionKey string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	conn, err := c.getOrConnect()
	if err != nil {
		return err
	}

	params := map[string]any{"sessionKey": sessionKey}
	_, err = c.rpc(conn, "session.kill", params, 5*time.Second)
	return err
}

// ---------- internal helpers ----------

// rpcRequest is the JSON-RPC-like envelope sent to the gateway.
type rpcRequest struct {
	Method string      `json:"method"`
	Params any `json:"params,omitempty"`
}

// rpcResponse is the JSON-RPC-like envelope received from the gateway.
type rpcResponse struct {
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

func (c *Client) rpc(conn *websocket.Conn, method string, params any, timeout time.Duration) (json.RawMessage, error) {
	req := rpcRequest{Method: method, Params: params}
	if err := conn.WriteJSON(req); err != nil {
		return nil, fmt.Errorf("write %s: %w", method, err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	var resp rpcResponse
	if err := conn.ReadJSON(&resp); err != nil {
		return nil, fmt.Errorf("read %s: %w", method, err)
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("rpc %s: %s", method, resp.Error)
	}
	return resp.Result, nil
}

func (c *Client) getOrConnect() (*websocket.Conn, error) {
	if c.conn != nil {
		return c.conn, nil
	}
	conn, err := c.connect()
	if err != nil {
		return nil, err
	}
	c.conn = conn
	return conn, nil
}

func (c *Client) connect() (*websocket.Conn, error) {
	if c.url == "" {
		return nil, fmt.Errorf("gateway not configured")
	}

	wsURL := httpToWS(c.url)

	header := http.Header{}
	if c.token != "" {
		header.Set("Authorization", "Bearer "+c.token)
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}
	conn, _, err := dialer.Dial(wsURL, header)
	if err != nil {
		return nil, fmt.Errorf("dial gateway: %w", err)
	}

	// If a password is required, send an auth handshake.
	if c.password != "" {
		authMsg := map[string]string{"method": "auth", "password": c.password}
		if err := conn.WriteJSON(authMsg); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("auth write: %w", err)
		}
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		var resp rpcResponse
		if err := conn.ReadJSON(&resp); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("auth read: %w", err)
		}
		if resp.Error != "" {
			_ = conn.Close()
			return nil, fmt.Errorf("auth failed: %s", resp.Error)
		}
	}

	return conn, nil
}

// httpToWS converts an http(s) URL to ws(s).
func httpToWS(u string) string {
	u = strings.TrimRight(u, "/")
	if strings.HasPrefix(u, "https://") {
		return "wss://" + strings.TrimPrefix(u, "https://")
	}
	if strings.HasPrefix(u, "http://") {
		return "ws://" + strings.TrimPrefix(u, "http://")
	}
	if strings.HasPrefix(u, "ws://") || strings.HasPrefix(u, "wss://") {
		return u
	}
	return "ws://" + u
}
