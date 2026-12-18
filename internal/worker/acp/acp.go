// Package acp is a client of the Agent Client Protocol
// (https://agentclientprotocol.com): JSON-RPC 2.0 over an agent's standard
// input and output, as much of it as a run needs.
package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

// ProtocolVersion is the version of ACP this client speaks.
const ProtocolVersion = 1

// Handler takes what the agent sends of its own accord.
type Handler interface {
	// Update is a session/update notification.
	Update(n SessionNotification)
	// Permission answers a session/request_permission request.
	Permission(r PermissionRequest) PermissionOutcome
}

// Conn is a connection to an agent.
type Conn struct {
	w       io.Writer
	handler Handler

	mu      sync.Mutex
	next    int64
	pending map[int64]chan response
	closed  chan struct{}
	err     error
}

type message struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method,omitempty"`
	Params  json.RawMessage  `json:"params,omitempty"`
	Result  json.RawMessage  `json:"result,omitempty"`
	Error   *Error           `json:"error,omitempty"`
}

type response struct {
	result json.RawMessage
	err    error
}

// Error is a JSON-RPC error.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s (%d)", e.Message, e.Code) }

// Connect reads the agent's messages from r until it ends, and writes to w.
func Connect(r io.Reader, w io.Writer, h Handler) *Conn {
	c := &Conn{w: w, handler: h, pending: map[int64]chan response{}, closed: make(chan struct{})}
	go c.read(r)
	return c
}

// Closed is closed once the agent's output ends; Err says why.
func (c *Conn) Closed() <-chan struct{} { return c.closed }

func (c *Conn) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// Call sends a request and decodes its result into result, unless nil.
func (c *Conn) Call(ctx context.Context, method string, params, result any) error {
	c.mu.Lock()
	c.next++
	id := c.next
	ch := make(chan response, 1)
	c.pending[id] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()
	raw, _ := json.Marshal(id)
	if err := c.send(message{ID: (*json.RawMessage)(&raw), Method: method, Params: mustJSON(params)}); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.closed:
		return fmt.Errorf("%s: the agent is gone: %w", method, c.Err())
	case r := <-ch:
		if r.err != nil {
			return fmt.Errorf("%s: %w", method, r.err)
		}
		if result != nil {
			return json.Unmarshal(r.result, result)
		}
		return nil
	}
}

// Notify sends a notification.
func (c *Conn) Notify(method string, params any) error {
	return c.send(message{Method: method, Params: mustJSON(params)})
}

func (c *Conn) send(m message) error {
	m.JSONRPC = "2.0"
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err = c.w.Write(append(b, '\n'))
	return err
}

func (c *Conn) read(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 32<<20)
	for sc.Scan() {
		var m message
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue // not the protocol: an agent's stray output
		}
		switch {
		case m.Method == "" && m.ID != nil:
			var id int64
			_ = json.Unmarshal(*m.ID, &id)
			c.mu.Lock()
			ch := c.pending[id]
			c.mu.Unlock()
			if ch != nil {
				r := response{result: m.Result}
				if m.Error != nil {
					r.err = m.Error
				}
				ch <- r
			}
		case m.ID != nil:
			go c.answer(m)
		case m.Method == "session/update":
			var n SessionNotification
			if json.Unmarshal(m.Params, &n) == nil {
				c.handler.Update(n)
			}
		}
	}
	c.mu.Lock()
	c.err = sc.Err()
	if c.err == nil {
		c.err = errors.New("its output ended")
	}
	c.mu.Unlock()
	close(c.closed)
}

// answer replies to a request of the agent's: permissions are the
// handler's; this client offers no files or terminals of its own.
func (c *Conn) answer(m message) {
	reply := message{ID: m.ID}
	switch m.Method {
	case "session/request_permission":
		var r PermissionRequest
		_ = json.Unmarshal(m.Params, &r)
		reply.Result = mustJSON(map[string]any{"outcome": c.handler.Permission(r)})
	default:
		reply.Error = &Error{Code: -32601, Message: "method not found: " + m.Method}
	}
	_ = c.send(reply)
}

func mustJSON(v any) json.RawMessage {
	if v == nil {
		return nil
	}
	b, _ := json.Marshal(v)
	return b
}
