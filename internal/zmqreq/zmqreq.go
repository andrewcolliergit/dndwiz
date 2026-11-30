// Package zmqreq sends one request to a ZeroMQ REP service and waits for its
// reply. dndwiz's microservices (dice roller, PDF exporter) all use it.
package zmqreq

import (
	"context"
	"fmt"
	"time"

	"github.com/go-zeromq/zmq4"
)

// Do sends payload to the REP socket at addr and returns its reply.
//
// Each call opens its own REQ socket. A REQ socket that misses a reply is
// stuck, so a fresh socket per request is the simplest way to recover from
// timeouts. The services are local, so the extra connection is cheap.
func Do(addr, payload string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	sock := zmq4.NewReq(ctx, zmq4.WithDialerMaxRetries(0), zmq4.WithDialerTimeout(timeout))
	defer sock.Close()

	reply := make(chan string, 1)
	failed := make(chan error, 1)
	go func() {
		if err := sock.Dial(addr); err != nil {
			failed <- err
			return
		}
		if err := sock.Send(zmq4.NewMsgString(payload)); err != nil {
			failed <- err
			return
		}
		msg, err := sock.Recv()
		if err != nil {
			failed <- err
			return
		}
		reply <- string(msg.Bytes())
	}()

	select {
	case s := <-reply:
		return s, nil
	case err := <-failed:
		return "", fmt.Errorf("%s: %w", addr, err)
	case <-ctx.Done():
		return "", fmt.Errorf("%s: no reply within %v", addr, timeout)
	}
}
