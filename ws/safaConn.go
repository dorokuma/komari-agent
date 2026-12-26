package ws

import (
	"errors"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const defaultWriteDeadline = 10 * time.Second

type SafeConn struct {
	conn         *websocket.Conn
	mu           sync.Mutex
	closeOnce    sync.Once
	writeTimeout time.Duration
}

func NewSafeConn(conn *websocket.Conn) *SafeConn {
	return &SafeConn{
		conn:         conn,
		mu:           sync.Mutex{},
		writeTimeout: defaultWriteDeadline,
	}
}

func (sc *SafeConn) effectiveWriteTimeout() time.Duration {
	if sc.writeTimeout > 0 {
		return sc.writeTimeout
	}
	return defaultWriteDeadline
}

func (sc *SafeConn) SetWriteTimeout(d time.Duration) {
	sc.mu.Lock()
	sc.writeTimeout = d
	sc.mu.Unlock()
}

func (sc *SafeConn) WriteMessage(messageType int, data []byte) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.conn == nil {
		return errors.New("websocket connection is nil")
	}
	if err := sc.conn.SetWriteDeadline(time.Now().Add(sc.effectiveWriteTimeout())); err != nil {
		return err
	}
	return sc.conn.WriteMessage(messageType, data)
}

func (sc *SafeConn) WriteJSON(v interface{}) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.conn == nil {
		return errors.New("websocket connection is nil")
	}
	if err := sc.conn.SetWriteDeadline(time.Now().Add(sc.effectiveWriteTimeout())); err != nil {
		return err
	}
	return sc.conn.WriteJSON(v)
}

func (sc *SafeConn) WriteControl(messageType int, data []byte, deadline time.Time) error {
	if sc.conn == nil {
		return errors.New("websocket connection is nil")
	}
	if deadline.IsZero() {
		deadline = time.Now().Add(defaultWriteDeadline)
	}
	return sc.conn.WriteControl(messageType, data, deadline)
}

// Close closes the underlying WebSocket connection exactly once without
// acquiring the write mutex so a blocked kernel write can be interrupted
// immediately instead of deadlocking cleanup.
func (sc *SafeConn) Close() error {
	var err error
	sc.closeOnce.Do(func() {
		if sc.conn != nil {
			err = sc.conn.Close()
		}
	})
	return err
}

func (sc *SafeConn) ReadMessage() (int, []byte, error) {
	return sc.conn.ReadMessage()
}

func (sc *SafeConn) ReadJSON(v interface{}) error {
	return sc.conn.ReadJSON(v)
}

func (sc *SafeConn) SetReadDeadline(t time.Time) error {
	return sc.conn.SetReadDeadline(t)
}

func (sc *SafeConn) SetPingHandler(h func(string) error) {
	sc.conn.SetPingHandler(h)
}

func (sc *SafeConn) SetPongHandler(h func(string) error) {
	sc.conn.SetPongHandler(h)
}

func (sc *SafeConn) GetConn() *websocket.Conn {
	return sc.conn
}
