// Hub fans out Redis events to this instance's WebSocket clients, filtered by role. A client with a full
// buffer is removed before the next event (so nothing is sent on its closed channel) and resyncs over REST.

package realtime

import (
	"context"
	"sync"
	"time"

	"simon-fleet-api/pkg/dto"
	"simon-fleet-api/pkg/security"

	"github.com/gofiber/contrib/websocket"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 50 * time.Second
	sendBuffer = 64
)

type Hub struct {
	rdb    *redis.Client
	logger *logrus.Logger

	mu      sync.RWMutex
	clients map[*client]struct{}
}

func NewHub(rdb *redis.Client, logger *logrus.Logger) *Hub {
	return &Hub{rdb: rdb, logger: logger, clients: make(map[*client]struct{})}
}

func (h *Hub) Run(ctx context.Context) {
	sub := h.rdb.Subscribe(ctx, dto.EventsChannel)
	defer sub.Close()

	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			payloads, err := Payloads([]byte(msg.Payload))
			if err != nil {
				h.logger.WithError(err).Warn("dropping malformed realtime event")
				continue
			}
			h.broadcast(payloads)
		}
	}
}

func (h *Hub) broadcast(p RolePayloads) {
	var slow []*client
	h.mu.RLock()
	for c := range h.clients {
		msg := p.For(c.role)
		if msg == nil {
			continue
		}
		select {
		case c.send <- msg:
		default:
			slow = append(slow, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range slow {
		h.remove(c)
	}
}

func (h *Hub) Serve(conn *websocket.Conn, role security.Role) {
	c := newClient(role)
	h.add(c)
	defer h.remove(c)

	go c.writeLoop(conn)

	conn.SetReadLimit(1024)
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (h *Hub) Close() {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		c.close()
	}
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	c.close()
}
