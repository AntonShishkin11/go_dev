package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
	"github.com/redis/go-redis/v9"
)

type Redis struct{ client *redis.Client }

func New(client *redis.Client) *Redis { return &Redis{client: client} }

func (r *Redis) Get(ctx context.Context, key string) (domain.ReportSummary, bool, error) {
	data, err := r.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return domain.ReportSummary{}, false, nil
	}
	if err != nil {
		return domain.ReportSummary{}, false, err
	}
	var report domain.ReportSummary
	if err := json.Unmarshal(data, &report); err != nil {
		return domain.ReportSummary{}, false, err
	}
	return report, true, nil
}

func (r *Redis) Set(ctx context.Context, key string, report domain.ReportSummary, ttl time.Duration) error {
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, key, data, ttl).Err()
}
