package ws

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func dialTestSafeConn(t *testing.T, handler func(*websocket.Conn)) (*SafeConn, func()) {
	t.Helper()
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		handler(c)
	}))

	raw, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		srv.Close()
		t.Fatalf("dial ws: %v", err)
	}
	sc := NewSafeConn(raw)
	return sc, func() {
		_ = sc.Close()
		srv.Close()
	}
}

func TestSafeConnCloseDoesNotDeadlockWhileWriteHoldsMutex(t *testing.T) {
	releaseServer := make(chan struct{})
	sc, cleanup := dialTestSafeConn(t, func(c *websocket.Conn) {
		<-releaseServer
	})
	defer func() {
		close(releaseServer)
		cleanup()
	}()

	// Hold sc.mu to simulate a writer goroutine blocked inside kernel write.
	sc.mu.Lock()
	closeDone := make(chan error, 1)
	go func() {
		closeDone <- sc.Close()
	}()

	select {
	case err := <-closeDone:
		if err != nil {
			sc.mu.Unlock()
			t.Fatalf("Close returned error: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		sc.mu.Unlock()
		t.Fatal("SafeConn.Close deadlocked waiting for write mutex")
	}
	sc.mu.Unlock()

	// Subsequent Close calls must be idempotent no-ops.
	if err := sc.Close(); err != nil {
		t.Fatalf("second Close returned error: %v", err)
	}
}

func TestSafeConnWriteEnforcesDeadlineOnStalledPeer(t *testing.T) {
	releaseServer := make(chan struct{})
	sc, cleanup := dialTestSafeConn(t, func(c *websocket.Conn) {
		// Never read from socket so TCP send buffer fills and blocks writes.
		<-releaseServer
	})
	defer func() {
		close(releaseServer)
		cleanup()
	}()

	sc.SetWriteTimeout(100 * time.Millisecond)
	payload := make([]byte, 256*1024)

	deadline := time.After(5 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("SafeConn.WriteMessage never timed out on stalled peer")
		default:
		}
		if err := sc.WriteMessage(websocket.BinaryMessage, payload); err != nil {
			// Write failed (timeout or connection error) as expected.
			return
		}
	}
}
