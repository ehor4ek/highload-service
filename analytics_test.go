package main

import (
	"math"
	"math/rand"
	"testing"
)

func TestWindow(t *testing.T) {
	var w Window
	for i := 1; i <= 60; i++ {
		w.Add(float64(i))
	}
	// остаются значения 11..60
	if w.Mean() != 35.5 {
		t.Fatalf("mean = %v", w.Mean())
	}
}

// точность прогноза и качество детекции на синтетике
func TestSynthetic(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	p := NewProcessor(1)
	var errSum float64
	var normal, fp, spikes, tp, n int

	for i := 0; i < 10000; i++ {
		rps := 500 + r.NormFloat64()*25
		spike := i > 100 && i%200 == 0
		if spike {
			rps *= 2
		}
		if i > windowSize && !spike {
			errSum += math.Abs(p.Last().PredictedRPS-rps) / rps
			n++
		}
		res := p.process(Metric{CPU: 50, RPS: rps})
		if spike {
			spikes++
			if res.Anomaly {
				tp++
			}
		} else {
			normal++
			if res.Anomaly {
				fp++
			}
		}
	}

	accuracy := 100 * (1 - errSum/float64(n))
	fpRate := 100 * float64(fp) / float64(normal)
	recall := 100 * float64(tp) / float64(spikes)
	t.Logf("accuracy=%.1f%% false_positive=%.1f%% recall=%.1f%%", accuracy, fpRate, recall)
	if accuracy < 70 || fpRate > 10 || recall < 70 {
		t.Fatal("quality below target")
	}
}
