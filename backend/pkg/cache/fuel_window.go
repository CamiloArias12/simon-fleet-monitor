// Each vehicle's recent fuel samples in a Redis sorted set (score = recorded_at ms), so late samples land in order.
// A missing key is rebuilt from PostgreSQL; trimming is relative to the newest sample so replayed batches keep context.

package cache

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type FuelWindows struct {
	rdb     *redis.Client
	history FuelHistory
	window  time.Duration
}

func NewFuelWindows(rdb *redis.Client, history FuelHistory, window time.Duration) *FuelWindows {
	return &FuelWindows{rdb: rdb, history: history, window: window}
}

const keyTTL = 2 * time.Hour

func fuelWindowKey(id uuid.UUID) string { return "vehicle:" + id.String() + ":fuel_window" }

func (r *FuelWindows) Append(ctx context.Context, vehicleID uuid.UUID, samples []dto.FuelSample) error {
	if len(samples) == 0 {
		return nil
	}
	key := fuelWindowKey(vehicleID)

	exists, err := r.rdb.Exists(ctx, key).Result()
	if err != nil {
		return err
	}
	if exists == 0 {
		newest := samples[len(samples)-1].At
		history, err := r.history.FuelHistory(ctx, vehicleID, newest.Add(-r.window))
		if err != nil {
			return err
		}
		samples = append(history, samples...)
	}

	members := make([]redis.Z, len(samples))
	for i, s := range samples {
		members[i] = redis.Z{Score: float64(s.At.UnixMilli()), Member: encodeSample(s)}
	}

	_, err = r.rdb.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.ZAdd(ctx, key, members...)
		pipe.Expire(ctx, key, keyTTL)
		return nil
	})
	if err != nil {
		return err
	}
	return r.trim(ctx, key)
}

func (r *FuelWindows) trim(ctx context.Context, key string) error {
	newest, err := r.rdb.ZRangeArgsWithScores(ctx, redis.ZRangeArgs{Key: key, Start: 0, Stop: 0, Rev: true}).Result()
	if err != nil || len(newest) == 0 {
		return err
	}
	cutoff := int64(newest[0].Score) - r.window.Milliseconds()
	return r.rdb.ZRemRangeByScore(ctx, key, "-inf", "("+strconv.FormatInt(cutoff, 10)).Err()
}

func (r *FuelWindows) Window(ctx context.Context, vehicleID uuid.UUID, since time.Time) ([]dto.FuelSample, error) {
	raw, err := r.rdb.ZRangeArgs(ctx, redis.ZRangeArgs{
		Key:     fuelWindowKey(vehicleID),
		Start:   strconv.FormatInt(since.UnixMilli(), 10),
		Stop:    "+inf",
		ByScore: true,
	}).Result()
	if err != nil {
		return nil, err
	}
	out := make([]dto.FuelSample, 0, len(raw))
	for _, m := range raw {
		s, err := decodeSample(m)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func encodeSample(s dto.FuelSample) string {
	return strconv.FormatInt(s.At.UnixMilli(), 10) + ":" + strconv.FormatFloat(s.Liters, 'f', -1, 64)
}

func decodeSample(m string) (dto.FuelSample, error) {
	msStr, litersStr, ok := strings.Cut(m, ":")
	if !ok {
		return dto.FuelSample{}, fmt.Errorf("malformed fuel sample %q", m)
	}
	ms, err := strconv.ParseInt(msStr, 10, 64)
	if err != nil {
		return dto.FuelSample{}, err
	}
	liters, err := strconv.ParseFloat(litersStr, 64)
	if err != nil {
		return dto.FuelSample{}, err
	}
	return dto.FuelSample{At: time.UnixMilli(ms).UTC(), Liters: liters}, nil
}
