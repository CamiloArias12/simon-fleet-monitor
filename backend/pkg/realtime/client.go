// One WebSocket connection with its own send buffer; writeLoop is its only writer goroutine.

package realtime

import (
	"sync"
	"time"

	"simon-fleet-api/pkg/security"

	"github.com/gofiber/contrib/websocket"
)

type client struct {
	role      security.Role
	send      chan []byte
	closeOnce sync.Once
}

func newClient(role security.Role) *client {
	return &client{role: role, send: make(chan []byte, sendBuffer)}
}

func (c *client) close() {
	c.closeOnce.Do(func() { close(c.send) })
}

func (c *client) writeLoop(conn *websocket.Conn) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
