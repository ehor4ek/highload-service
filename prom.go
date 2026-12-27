package main

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	requestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "app_requests_total",
		Help: "HTTP requests",
	}, []string{"method", "code"})

	requestDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "app_request_duration_seconds",
		Help:    "HTTP latency",
		Buckets: []float64{.0005, .001, .0025, .005, .01, .025, .05, .1, .25, .5},
	})

	processDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "app_process_duration_seconds",
		Help:    "Analytics time per event",
		Buckets: prometheus.ExponentialBuckets(0.000001, 4, 8),
	})

	anomaliesTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "app_anomalies_total",
		Help: "Detected anomalies",
	})

	anomalyRate = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "app_anomaly_rate",
		Help: "Share of anomalies since start",
	})

	predictedRPS = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "app_predicted_rps",
		Help: "Rolling average of RPS",
	})

	redisDropped = promauto.NewCounter(prometheus.CounterOpts{
		Name: "app_redis_dropped_total",
		Help: "Results not queued for Redis",
	})

	redisErrors = promauto.NewCounter(prometheus.CounterOpts{
		Name: "app_redis_errors_total",
		Help: "Redis errors",
	})
)
