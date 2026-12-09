package monitor

import (
	"context"
	"strings"
	"testing"
	"time"
)

// latencyCheck — проверка цепочки с историей: задержка i-го запуска — ms(i); отрицательное — сбой.
func latencyCheck(ms func(i int) float64) Check {
	i := 0
	return Check{ID: CheckChain, Name: "Цепочка", History: true, Run: func(context.Context) Result {
		v := ms(i)
		i++
		if v < 0 {
			return Result{Status: StatusFail, Detail: "нет ответа"}
		}
		return Result{Status: StatusOK, Ms: &v}
	}}
}

func constant(v float64) func(int) float64 { return func(int) float64 { return v } }

// newSlowMonitor — монитор с проверкой каждую минуту и предупреждением «выше 500 мс за 30 мин».
func newSlowMonitor(ms func(int) float64) (*Monitor, *recorder, *recorder, *time.Time) {
	m, general, clock := newTestMonitor(3, latencyCheck(ms))
	admins := &recorder{}
	m.SetSlowWatch(&SlowWatch{Threshold: 500 * time.Millisecond, Window: 30 * time.Minute, Recover: 10 * time.Minute, Notifier: admins})
	return m, general, admins, clock
}

func runMinutes(m *Monitor, clock *time.Time, n int) {
	for i := 0; i < n; i++ {
		m.RunOnce(context.Background())
		*clock = clock.Add(time.Minute)
	}
}

func TestSlowWatch(t *testing.T) {
	tests := []struct {
		name    string
		ms      func(int) float64
		minutes int
		want    []string // префиксы сообщений администраторам по порядку
	}{
		{"обычная задержка — тишина", constant(230), 60, nil},
		{"редкие выбросы — тишина", func(i int) float64 {
			if i%10 == 0 {
				return 5000
			}
			return 230
		}, 60, nil},
		{"сплошь медленно, но меньше получаса — ещё рано", constant(900), 29, nil},
		{"сплошь медленно полчаса — предупреждение один раз", constant(900), 60, []string{"🟡 Высокая задержка через цепочку: за 30 мин 30 из 30 проверок дольше 500 мс, медиана 900 мс"}},
		{"тормозит каждое третье соединение — предупреждение", func(i int) float64 {
			if i%3 == 0 {
				return 850
			}
			return 230
		}, 40, []string{"🟡 Высокая задержка через цепочку: за 30 мин 10 из 30"}},
		{"цепочка не отвечает — считается медленной", constant(-1), 31, []string{"🟡 Высокая задержка через цепочку: за 30 мин 30 из 30 проверок дольше 500 мс, медиана — цепочка не отвечает"}},
		{"медленно час, потом норма — предупреждение и восстановление", func(i int) float64 {
			if i < 60 {
				return 900
			}
			return 230
		}, 90, []string{"🟡 Высокая задержка", "🟢 Задержка через цепочку снова в норме: медиана 230 мс за 10 мин"}},
		{"после восстановления проблема вернулась — новое предупреждение", func(i int) float64 {
			if i < 60 || i >= 100 {
				return 900
			}
			return 230
		}, 150, []string{"🟡 Высокая задержка", "🟢 Задержка через цепочку снова в норме", "🟡 Высокая задержка"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _, admins, clock := newSlowMonitor(tt.ms)
			runMinutes(m, clock, tt.minutes)
			if len(admins.msgs) != len(tt.want) {
				t.Fatalf("сообщения: %q", admins.msgs)
			}
			for i, w := range tt.want {
				if !strings.HasPrefix(admins.msgs[i], w) {
					t.Errorf("сообщение %d: %q, ждали начало %q", i, admins.msgs[i], w)
				}
			}
		})
	}
}

// Предупреждение о задержке идёт только администраторам, в общий чат тревог — нет.
func TestSlowWatchOnlyToAdmins(t *testing.T) {
	m, general, admins, clock := newSlowMonitor(constant(900))
	runMinutes(m, clock, 40)
	if len(admins.msgs) != 1 {
		t.Fatalf("администраторам: %q", admins.msgs)
	}
	for _, msg := range general.msgs {
		if strings.Contains(msg, "задержк") {
			t.Errorf("в общий чат ушло: %q", msg)
		}
	}
}

func TestSlowWatchRecoveryDuration(t *testing.T) {
	m, _, admins, clock := newSlowMonitor(func(i int) float64 {
		if i < 60 {
			return 900
		}
		return 230
	})
	runMinutes(m, clock, 90)
	if len(admins.msgs) != 2 || !strings.HasSuffix(admins.msgs[1], "(была высокой 1 ч 8 мин)") {
		t.Errorf("сообщения: %q", admins.msgs)
	}
}

// После перезапуска история восстанавливается из базы — судить можно сразу, полчаса ждать не нужно.
func TestSlowWatchAfterRestore(t *testing.T) {
	m, _, admins, clock := newSlowMonitor(constant(900))
	p := &memPersister{}
	for i := 30; i >= 1; i-- {
		v := 900.0
		p.points = append(p.points, Point{At: clock.Add(-time.Duration(i) * time.Minute), Ms: &v, Status: StatusOK})
	}
	m.SetPersister(p)
	if err := m.Restore(context.Background()); err != nil {
		t.Fatal(err)
	}
	runMinutes(m, clock, 1)
	if len(admins.msgs) != 1 {
		t.Errorf("после восстановления истории: %q", admins.msgs)
	}
}

func TestSlowWatchDisabled(t *testing.T) {
	admins := &recorder{}
	tests := []struct {
		name  string
		watch *SlowWatch
	}{
		{"не задано", nil},
		{"нулевой порог", &SlowWatch{Window: 30 * time.Minute, Notifier: admins}},
		{"нулевое окно", &SlowWatch{Threshold: 500 * time.Millisecond, Notifier: admins}},
		{"без получателя", &SlowWatch{Threshold: 500 * time.Millisecond, Window: 30 * time.Minute}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, general, clock := newTestMonitor(3, latencyCheck(constant(900)))
			m.SetSlowWatch(tt.watch)
			runMinutes(m, clock, 40)
			if len(general.msgs)+len(admins.msgs) != 0 {
				t.Errorf("сообщения: %q %q", general.msgs, admins.msgs)
			}
		})
	}
}
