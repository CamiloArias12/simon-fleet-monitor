// Push notifications through Firebase Cloud Messaging (Android directly, iOS through APNs). On Android they go to the
// app's high-importance channel so they pop up. Unregistered tokens are returned for deletion; an error only when nothing was delivered.

package push

import (
	"context"
	"fmt"

	"simon-fleet-api/pkg/dto"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

const (
	fcmMaxTokens     = 500
	androidChannelID = "fuel-alerts"
)

type FCMSender struct {
	client *messaging.Client
}

func NewFCMSender(ctx context.Context, credentialsFile string) (*FCMSender, error) {
	app, err := firebase.NewApp(ctx, nil, option.WithAuthCredentialsFile(option.ServiceAccount, credentialsFile))
	if err != nil {
		return nil, fmt.Errorf("initializing firebase: %w", err)
	}
	client, err := app.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("initializing FCM: %w", err)
	}
	return &FCMSender{client: client}, nil
}

func (s *FCMSender) Send(ctx context.Context, tokens []string, n dto.PushNotification) ([]string, error) {
	var invalid []string
	delivered, failed := 0, 0
	var lastErr error

	for start := 0; start < len(tokens); start += fcmMaxTokens {
		batch := tokens[start:min(start+fcmMaxTokens, len(tokens))]
		resp, err := s.client.SendEachForMulticast(ctx, &messaging.MulticastMessage{
			//lint:ignore SA1019 FIDs are a different identifier the app does not use.
			Tokens:       batch,
			Notification: &messaging.Notification{Title: n.Title, Body: n.Body},
			Data:         n.Data,
			Android: &messaging.AndroidConfig{
				Priority: "high",
				Notification: &messaging.AndroidNotification{
					ChannelID: androidChannelID, Priority: messaging.PriorityMax, Sound: "default",
					DefaultVibrateTimings: true, Visibility: messaging.VisibilityPublic,
				},
			},
			APNS: &messaging.APNSConfig{Payload: &messaging.APNSPayload{
				Aps: &messaging.Aps{Sound: "default"},
			}},
		})
		if err != nil {
			return invalid, fmt.Errorf("sending FCM multicast: %w", err)
		}
		for i, r := range resp.Responses {
			switch {
			case r.Success:
				delivered++
			case messaging.IsUnregistered(r.Error):
				invalid = append(invalid, batch[i])
			default:
				failed++
				lastErr = r.Error
			}
		}
	}

	if delivered == 0 && failed > 0 {
		return invalid, fmt.Errorf("no notification delivered: %w", lastErr)
	}
	return invalid, nil
}
