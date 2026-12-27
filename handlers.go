package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	proc  *Processor
	cache *Cache
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /analyze", instrument(s.ingest))
	mux.Handle("GET /analyze", instrument(s.result))
	mux.Handle("GET /analyze/anomalies", instrument(s.anomalies))
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	return mux
}

// прием метрики
func (s *Server) ingest(w http.ResponseWriter, r *http.Request) {
	var m Metric
	body := http.MaxBytesReader(w, r.Body, 1024)
	if err := json.NewDecoder(body).Decode(&m); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if m.CPU < 0 || m.CPU > 100 || m.RPS < 0 {
		http.Error(w, "bad values", http.StatusBadRequest)
		return
	}
	if m.Timestamp == 0 {
		m.Timestamp = time.Now().Unix()
	}
	if !s.proc.Submit(m) {
		http.Error(w, "queue full", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

// текущий результат: сначала кэш, потом память
func (s *Server) result(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if data, err := s.cache.Last(r.Context()); err == nil {
		w.Header().Set("X-Cache", "HIT")
		w.Write(data)
		return
	}
	w.Header().Set("X-Cache", "MISS")
	json.NewEncoder(w).Encode(s.proc.Last())
}

func (s *Server) anomalies(w http.ResponseWriter, r *http.Request) {
	list, err := s.cache.Anomalies(r.Context())
	if err != nil {
		http.Error(w, "redis unavailable", http.StatusServiceUnavailable)
		return
	}
	items := make([]json.RawMessage, 0, len(list))
	for _, v := range list {
		items = append(items, json.RawMessage(v))
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// statusWriter запоминает код ответа
type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}

func instrument(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, code: http.StatusOK}
		next(sw, r)
		requestDuration.Observe(time.Since(start).Seconds())
		requestsTotal.WithLabelValues(r.Method, strconv.Itoa(sw.code)).Inc()
	})
}
