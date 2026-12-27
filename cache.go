package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	lastKey      = "analytics:last"
	anomalyKey   = "analytics:anomalies"
	anomalyLimit = 100
	redisTimeout = 200 * time.Millisecond
)

type Cache struct {
	client *redis.Client
}

func NewCache(addr string) *Cache {
	return &Cache{client: redis.NewClient(&redis.Options{Addr: addr})}
}

// Writer пишет результаты в Redis пачками
func (c *Cache) Writer(in <-chan Result, done chan<- struct{}) {
	defer close(done)
	for res := range in {
		batch := []Result{res}
		for len(batch) < 100 && len(in) > 0 {
			batch = append(batch, <-in)
		}
		if err := c.save(batch); err != nil {
			redisErrors.Inc()
			log.Printf("redis write: %v", err)
		}
	}
}

func (c *Cache) save(batch []Result) error {
	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()

	pipe := c.client.Pipeline()
	for _, res := range batch {
		if !res.Anomaly {
			continue
		}
		data, err := json.Marshal(res)
		if err != nil {
			return err
		}
		log.Printf("anomaly: %s", data)
		pipe.LPush(ctx, anomalyKey, data)
		pipe.LTrim(ctx, anomalyKey, 0, anomalyLimit-1)
	}

	data, err := json.Marshal(batch[len(batch)-1])
	if err != nil {
		return err
	}
	pipe.Set(ctx, lastKey, data, time.Minute)
	_, err = pipe.Exec(ctx)
	return err
}

// Last читает последний результат из кэша
func (c *Cache) Last(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()
	return c.client.Get(ctx, lastKey).Bytes()
}

// Anomalies читает последние аномалии
func (c *Cache) Anomalies(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()
	return c.client.LRange(ctx, anomalyKey, 0, anomalyLimit-1).Result()
}
