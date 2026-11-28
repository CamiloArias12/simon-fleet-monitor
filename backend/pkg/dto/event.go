// Realtime events published on Redis Pub/Sub and forwarded to WebSocket clients.
// vehicle.updated reaches every role; alert.* reaches admins only.

package dto

const EventsChannel = "fleet:events"

const (
	EventVehicleUpdated = "vehicle.updated"
	EventAlertCreated   = "alert.created"
	EventAlertUpdated   = "alert.updated"
)

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}
