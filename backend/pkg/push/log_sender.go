// Push sender that only logs, used when FCM is disabled so the alert flow runs end to end locally.

package push

import (
	"context"

	"simon-fleet-api/pkg/dto"

	"github.com/sirupsen/logrus"
)

type LogSender struct {
	logger *logrus.Logger
}

func NewLogSender(logger *logrus.Logger) *LogSender {
	return &LogSender{logger: logger}
}

func (s *LogSender) Send(_ context.Context, tokens []string, n dto.PushNotification) ([]string, error) {
	s.logger.WithFields(logrus.Fields{
		"tokens": len(tokens),
		"title":  n.Title,
		"body":   n.Body,
		"data":   n.Data,
	}).Info("push notification (FCM disabled, not sent)")
	return nil, nil
}
