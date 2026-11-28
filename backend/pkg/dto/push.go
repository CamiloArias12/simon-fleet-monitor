// Push token registration and the notification sent to phones.

package dto

type RegisterPushTokenRequest struct {
	Token    string `json:"token" validate:"required,max=255"`
	Platform string `json:"platform" validate:"required,oneof=ios android"`
}

type PushNotification struct {
	Title string
	Body  string
	Data  map[string]string
}
