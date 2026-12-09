package monitor

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"
)

// SlowWatch — предупреждение, когда задержка цепочки долго высокая: за Window хотя бы четверть
// проверок (slowShare) не быстрее Threshold. Так ловится и сплошная медленная сеть, и случай, когда
// тормозит каждое третье соединение, а редкие одиночные выбросы — нет. Сбой цепочки считается медленным.
// «Снова в норме» — когда за Recover медленных проверок станет меньше четверти.
// Сообщения идут в свой Notifier (только администраторам), а не в общий чат тревог.
type SlowWatch struct {
	Threshold time.Duration
	Window    time.Duration
	Recover   time.Duration
	Notifier  Notifier
}

const (
	// slowShare — с какой доли медленных проверок задержка считается высокой.
	slowShare = 0.25
	// minCoverage — какая доля проверок окна должна быть в истории, чтобы судить.
	minCoverage = 0.8
)

// slowState — открытое предупреждение о высокой задержке.
type slowState struct {
	alerted bool
	since   time.Time // начало окна, в котором задержку сочли высокой
	// recovered — когда сообщили «снова в норме»: новое предупреждение — только по проверкам после этого,
	// иначе старые медленные точки в окне сразу подняли бы его снова.
	recovered time.Time
}

// slowStats — проверки цепочки за окно.
type slowStats struct {
	total, slow int
	median      float64 // мс; +Inf — больше половины проверок не прошли
}

func (s slowStats) high() bool { return float64(s.slow) >= float64(s.total)*slowShare }

// SetSlowWatch включает предупреждение о высокой задержке; nil — выключить.
func (m *Monitor) SetSlowWatch(w *SlowWatch) {
	m.mu.Lock()
	m.slowWatch = w
	m.slow = slowState{}
	m.mu.Unlock()
}

// windowStats — точки истории за (now-window, now]. ok = false, если история не покрывает окно
// (после первого запуска) или проверок в нём меньше minCoverage от ожидаемого.
func (m *Monitor) windowStats(now time.Time, window, threshold time.Duration) (s slowStats, ok bool) {
	if len(m.history) == 0 || now.Sub(m.history[0].At) < window-m.interval {
		return s, false
	}
	limit := float64(threshold.Milliseconds())
	var values []float64
	for i := len(m.history) - 1; i >= 0 && now.Sub(m.history[i].At) < window; i-- {
		v := math.Inf(1)
		if ms := m.history[i].Ms; ms != nil {
			v = *ms
		}
		values = append(values, v)
		if v >= limit {
			s.slow++
		}
	}
	s.total = len(values)
	expected := 1.0
	if m.interval > 0 {
		expected = float64(window) / float64(m.interval)
	}
	if s.total == 0 || float64(s.total) < expected*minCoverage {
		return s, false
	}
	sort.Float64s(values)
	s.median = values[len(values)/2]
	return s, true
}

// checkSlow решает, пора ли предупредить или сообщить о восстановлении. Вызывается под m.mu.
func (m *Monitor) checkSlow(now time.Time) (Notifier, string) {
	w := m.slowWatch
	if w == nil || w.Notifier == nil || w.Threshold <= 0 || w.Window <= 0 {
		return nil, ""
	}
	limit := w.Threshold.Milliseconds()
	if !m.slow.alerted {
		if !m.slow.recovered.IsZero() && now.Sub(m.slow.recovered) < w.Window {
			return nil, ""
		}
		s, ok := m.windowStats(now, w.Window, w.Threshold)
		if !ok || !s.high() {
			return nil, ""
		}
		m.slow = slowState{alerted: true, since: now.Add(-w.Window)}
		return w.Notifier, fmt.Sprintf("🟡 Высокая задержка через цепочку: за %s %d из %d проверок дольше %d мс, медиана %s",
			FormatDuration(w.Window), s.slow, s.total, limit, medianText(s.median))
	}
	recover := w.Recover
	if recover <= 0 {
		recover = w.Window
	}
	s, ok := m.windowStats(now, recover, w.Threshold)
	if !ok || s.high() {
		return nil, ""
	}
	since := m.slow.since
	m.slow = slowState{recovered: now}
	return w.Notifier, fmt.Sprintf("🟢 Задержка через цепочку снова в норме: медиана %s за %s (была высокой %s)",
		medianText(s.median), FormatDuration(recover), FormatDuration(now.Sub(since)))
}

func medianText(ms float64) string {
	if math.IsInf(ms, 1) {
		return "— цепочка не отвечает"
	}
	return latency(time.Duration(ms * float64(time.Millisecond)))
}

// alertSlow отправляет сообщение checkSlow, если оно есть.
func alertSlow(ctx context.Context, n Notifier, text string) {
	if n != nil && text != "" {
		n.Alert(ctx, text)
	}
}
