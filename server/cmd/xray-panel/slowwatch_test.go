package main

import (
	"context"
	"testing"
	"time"

	"xraypanel/internal/config"
)

type nopNotifier struct{}

func (nopNotifier) Alert(context.Context, string) {}

func TestSlowWatchFromConfig(t *testing.T) {
	tests := []struct {
		name       string
		ms, mins   int
		wantNil    bool
		wantLimit  time.Duration
		wantWindow time.Duration
	}{
		{"по умолчанию: 500 мс за 30 мин", 500, 30, false, 500 * time.Millisecond, 30 * time.Minute},
		{"свой порог и окно", 800, 15, false, 800 * time.Millisecond, 15 * time.Minute},
		{"порог 0 — выключено", 0, 30, true, 0, 0},
		{"окно 0 — выключено", 500, 0, true, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := slowWatch(&config.Config{MonitorSlowAlertMs: tt.ms, MonitorSlowAlertMinutes: tt.mins}, nopNotifier{})
			if tt.wantNil {
				if w != nil {
					t.Fatalf("ждали выключено, получили %+v", w)
				}
				return
			}
			if w == nil || w.Threshold != tt.wantLimit || w.Window != tt.wantWindow || w.Recover != slowRecoverWindow || w.Notifier == nil {
				t.Errorf("получили %+v", w)
			}
		})
	}
}
