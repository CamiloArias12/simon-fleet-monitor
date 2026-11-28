// Device-side offline buffer: readings stay buffered on network errors, 429 or 5xx and are retried;
// the API discards duplicates.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"simon-fleet-api/pkg/dto"
)

const maxBuffered = 5000

type sender struct {
	api    string
	key    string
	client *http.Client
	buffer []dto.ReadingInput
}

func newSender(api, key string) *sender {
	return &sender{api: api, key: key, client: &http.Client{Timeout: 5 * time.Second}}
}

func (s *sender) add(r dto.ReadingInput) {
	s.buffer = append(s.buffer, r)
	if len(s.buffer) > maxBuffered {
		s.buffer = s.buffer[len(s.buffer)-maxBuffered:]
	}
}

func (s *sender) flush(ctx context.Context) (sent int, err error) {
	for len(s.buffer) > 0 {
		n := min(len(s.buffer), dto.MaxReadingsPerRequest)
		status, err := s.post(ctx, s.buffer[:n])
		switch {
		case err != nil:
			return sent, err
		case status == http.StatusAccepted, status == http.StatusUnprocessableEntity:
			s.buffer = s.buffer[n:]
			sent += n
		default:
			return sent, fmt.Errorf("API answered %d", status)
		}
	}
	return sent, nil
}

func (s *sender) post(ctx context.Context, readings []dto.ReadingInput) (int, error) {
	body, err := json.Marshal(dto.TelemetryRequest{Readings: readings})
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.api+"/telemetry", bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-Key", s.key)
	res, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	_ = res.Body.Close()
	return res.StatusCode, nil
}
