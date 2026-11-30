// Package dndapi reads D&D rules data from the dnd-api service, which proxies
// the D&D 5e API (dnd5eapi.co). dndwiz's own model stays the source of truth
// for what a character is; this package only adds detail, such as the full
// text of traits and feats. Every lookup can fail, so callers fall back to the
// local model.
package dndapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"dndwiz/internal/zmqreq"
)

// DefaultAddr is where dndwiz expects dnd-api. Its own default is port 5555,
// which the dice roller uses, so start it with ZMQ_BIND=tcp://*:5557. It must
// also run with DND_API_VERSION=2024: the 2014 data has no Goliaths, Orcs, or
// most backgrounds.
const DefaultAddr = "tcp://127.0.0.1:5557"

var (
	// ErrUnavailable means the service, or the API behind it, couldn't be
	// reached. Falling back to local data is the right response.
	ErrUnavailable = errors.New("D&D API is not available")
	// ErrNotFound means the API has no such record.
	ErrNotFound = errors.New("not found in the D&D API")
)

// Query names one API record or list. Use Resource and Index for a record
// ("species", "elf"), Resource alone for a list, or Path for any API path,
// such as a url taken from an earlier result.
type Query struct {
	Resource string `json:"resource,omitempty"`
	Index    string `json:"index,omitempty"`
	Path     string `json:"path,omitempty"`
}

func (q Query) String() string {
	if q.Path != "" {
		return q.Path
	}
	if q.Index != "" {
		return q.Resource + "/" + q.Index
	}
	return q.Resource
}

// Getter fetches the raw JSON for a query. Client implements it; tests use
// fakes.
type Getter interface {
	Get(Query) (json.RawMessage, error)
}

// Client talks to dnd-api over ZeroMQ.
type Client struct {
	Addr    string
	Timeout time.Duration
}

// NewClient returns a Client for addr, or DefaultAddr when addr is empty. The
// timeout allows for the service's own 10 second wait on the upstream API.
func NewClient(addr string) Client {
	if addr == "" {
		addr = DefaultAddr
	}
	return Client{Addr: addr, Timeout: 15 * time.Second}
}

type reply struct {
	Status  string          `json:"status"`
	Data    json.RawMessage `json:"data"`
	Code    int             `json:"code"`
	Message string          `json:"message"`
}

func (c Client) Get(q Query) (json.RawMessage, error) {
	payload, err := json.Marshal(q)
	if err != nil {
		return nil, err
	}
	raw, err := zmqreq.Do(c.Addr, string(payload), c.Timeout)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}

	var r reply
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("D&D API service sent an unreadable reply for %s", q)
	}
	switch {
	case r.Status == "ok" && len(r.Data) > 0:
		return r.Data, nil
	case r.Code == 404:
		return nil, fmt.Errorf("%w: %s", ErrNotFound, q)
	case r.Code == 502 || r.Code == 504:
		return nil, fmt.Errorf("%w: %s", ErrUnavailable, r.Message)
	case r.Status == "error":
		return nil, fmt.Errorf("D&D API service: %s (code %d) for %s", r.Message, r.Code, q)
	}
	return nil, fmt.Errorf("D&D API service sent an unexpected reply for %s", q)
}
