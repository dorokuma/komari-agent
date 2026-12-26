package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/komari-monitor/komari-agent/ws"
)

func TestHandleWebSocketMessagesRefreshesDeadlineOnPong(t *testing.T) {
	upgrader := websocket.Upgrader{}
	stopServer := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		// Default gorilla PingHandler responds with Pong when ReadMessage pumps control frames.
		for {
			if _, _, err := c.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer func() {
		close(stopServer)
		srv.Close()
	}()

	raw, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	sc := ws.NewSafeConn(raw)
	defer sc.Close()

	const readWait = 80 * time.Millisecond
	done := make(chan struct{})
	go handleWebSocketMessagesWithReadWait(sc, done, readWait)

	pingStop := make(chan struct{})
	pingDone := make(chan struct{})
	go func() {
		defer close(pingDone)
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-pingStop:
				return
			case <-ticker.C:
				if err := sc.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()

	select {
	case <-done:
		close(pingStop)
		<-pingDone
		t.Fatal("handleWebSocketMessages exited despite timely Pong responses")
	case <-time.After(3 * readWait):
	}

	close(pingStop)
	<-pingDone
	_ = sc.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handleWebSocketMessages did not exit after close")
	}
}

func TestHandleWebSocketMessagesTimesOutOnSilentPeer(t *testing.T) {
	upgrader := websocket.Upgrader{}
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		// Simulate blackhole peer: neither sends frames nor reads/answers pings.
		<-release
	}))
	defer func() {
		close(release)
		srv.Close()
	}()

	raw, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	sc := ws.NewSafeConn(raw)
	defer sc.Close()

	done := make(chan struct{})
	go handleWebSocketMessagesWithReadWait(sc, done, 60*time.Millisecond)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handleWebSocketMessages did not time out on silent peer")
	}
}
