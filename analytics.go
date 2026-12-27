package main

import "math"

const (
	windowSize = 50
	threshold  = 2.0
	minSamples = 10 // до этого аномалии не ищем
)

// Window - кольцевой буфер последних значений
type Window struct {
	data  [windowSize]float64
	next  int
	count int
}

// Add добавляет значение, вытесняя самое старое
func (w *Window) Add(v float64) {
	w.data[w.next] = v
	w.next = (w.next + 1) % windowSize
	if w.count < windowSize {
		w.count++
	}
}

// Mean возвращает rolling average
func (w *Window) Mean() float64 {
	if w.count == 0 {
		return 0
	}
	sum := 0.0
	for i := 0; i < w.count; i++ {
		sum += w.data[i]
	}
	return sum / float64(w.count)
}

// Std возвращает стандартное отклонение
func (w *Window) Std() float64 {
	if w.count < 2 {
		return 0
	}
	mean := w.Mean()
	sum := 0.0
	for i := 0; i < w.count; i++ {
		d := w.data[i] - mean
		sum += d * d
	}
	return math.Sqrt(sum / float64(w.count))
}

// ZScore считает отклонение значения от окна
func (w *Window) ZScore(v float64) float64 {
	std := w.Std()
	if w.count < minSamples || std == 0 {
		return 0
	}
	return (v - w.Mean()) / std
}
