package main

import (
	"math"
	"sync"
	"time"
)

// Metric - входное событие
type Metric struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
}

// Result - состояние аналитики после события
type Result struct {
	Timestamp    int64   `json:"timestamp"`
	PredictedRPS float64 `json:"predicted_rps"`
	PredictedCPU float64 `json:"predicted_cpu"`
	ZScoreRPS    float64 `json:"zscore_rps"`
	ZScoreCPU    float64 `json:"zscore_cpu"`
	Anomaly      bool    `json:"anomaly"`
	Processed    int64   `json:"processed"`
	Anomalies    int64   `json:"anomalies"`
}

// Processor обрабатывает метрики из канала
type Processor struct {
	input  chan Metric
	output chan Result // результаты для записи в Redis

	rps Window
	cpu Window

	mu   sync.RWMutex
	last Result
}

func NewProcessor(buffer int) *Processor {
	return &Processor{
		input:  make(chan Metric, buffer),
		output: make(chan Result, buffer),
	}
}

// Submit кладет метрику в очередь, false если очередь полна
func (p *Processor) Submit(m Metric) bool {
	select {
	case p.input <- m:
		return true
	default:
		return false
	}
}

// Run работает в одной горутине, поэтому окна без мьютекса
func (p *Processor) Run() {
	for m := range p.input {
		start := time.Now()
		res := p.process(m)
		processDuration.Observe(time.Since(start).Seconds())

		select {
		case p.output <- res:
		default:
			redisDropped.Inc()
		}
	}
	close(p.output)
}

func (p *Processor) process(m Metric) Result {
	// z-score считаем по окну без текущего значения
	zr := p.rps.ZScore(m.RPS)
	zc := p.cpu.ZScore(m.CPU)
	anomaly := math.Abs(zr) > threshold || math.Abs(zc) > threshold

	p.rps.Add(m.RPS)
	p.cpu.Add(m.CPU)

	p.mu.Lock()
	defer p.mu.Unlock()

	p.last.Timestamp = m.Timestamp
	p.last.PredictedRPS = p.rps.Mean()
	p.last.PredictedCPU = p.cpu.Mean()
	p.last.ZScoreRPS = zr
	p.last.ZScoreCPU = zc
	p.last.Anomaly = anomaly
	p.last.Processed++
	if anomaly {
		p.last.Anomalies++
		anomaliesTotal.Inc()
	}

	predictedRPS.Set(p.last.PredictedRPS)
	anomalyRate.Set(float64(p.last.Anomalies) / float64(p.last.Processed))
	return p.last
}

// Last возвращает последний результат
func (p *Processor) Last() Result {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.last
}
