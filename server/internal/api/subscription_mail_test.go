package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"xraypanel/internal/store"
)

// paidIn задаёт пользователю срок подписки now+d; nil — бессрочно.
func paidIn(e *env, userID int64, now time.Time, d *time.Duration) {
	e.t.Helper()
	var paid *time.Time
	if d != nil {
		t := now.Add(*d)
		paid = &t
	}
	if err := e.st.SetSubscription(context.Background(), userID, nil, paid); err != nil {
		e.t.Fatal(err)
	}
}

func dur(d time.Duration) *time.Duration { return &d }

// sentSubjects — темы писем на адрес to.
func sentSubjects(e *env, box *mailbox, to string) []string {
	e.app.WaitMail()
	var out []string
	for _, m := range box.all() {
		if m.To == to {
			out = append(out, m.Subject)
		}
	}
	return out
}

func TestSendSubscriptionMails(t *testing.T) {
	const (
		soon    = "Подписка скоро закончится"
		expired = "Подписка закончилась"
	)
	tests := []struct {
		name   string
		status string
		paid   *time.Duration
		want   []string
	}{
		{"до конца два дня — предупреждение", store.UserApproved, dur(48 * time.Hour), []string{soon}},
		{"до конца десять дней — рано", store.UserApproved, dur(240 * time.Hour), nil},
		{"до конца полчаса — ждём письма об окончании", store.UserApproved, dur(30 * time.Minute), nil},
		{"закончилась минуту назад", store.UserApproved, dur(-time.Minute), []string{expired}},
		{"закончилась пять дней назад — уже не пишем", store.UserApproved, dur(-120 * time.Hour), nil},
		{"бессрочная", store.UserApproved, nil, nil},
		{"заблокирован", store.UserSuspended, dur(48 * time.Hour), nil},
		{"заявка не подтверждена", store.UserPending, dur(-time.Minute), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, box := withMail(t)
			u := e.makeUser("user@example.com", withStatus(tt.status))
			now := time.Now()
			paidIn(e, u.ID, now, tt.paid)

			sent, err := e.app.SendSubscriptionMails(context.Background(), now)

			got := sentSubjects(e, box, "user@example.com")
			if err != nil || sent != len(tt.want) || strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("отправлено %d %q, err %v; ждали %q", sent, got, err, tt.want)
			}
			if again, _ := e.app.SendSubscriptionMails(context.Background(), now); again != 0 {
				t.Errorf("повторная проверка отправила ещё %d", again)
			}
		})
	}
}

func TestSubscriptionMailContent(t *testing.T) {
	e, box := withMail(t)
	u := e.makeUser("user@example.com")
	paid := time.Date(2030, 3, 5, 23, 59, 59, 0, time.Local)
	ctx := context.Background()
	if err := e.st.SetSubscription(ctx, u.ID, nil, &paid); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		now     time.Time
		subject string
		want    []string
	}{
		{"предупреждение", paid.Add(-48 * time.Hour), "Подписка скоро закончится",
			[]string{"действует до 05.03.2030 включительно", "https://panel.example.com/", "Открыть кабинет"}},
		{"окончание", paid.Add(time.Minute), "Подписка закончилась",
			[]string{"закончился 05.03.2030", "заработает сам", "https://panel.example.com/"}},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if n, err := e.app.SendSubscriptionMails(ctx, tt.now); n != 1 || err != nil {
				t.Fatalf("отправлено %d, err %v", n, err)
			}
			e.app.WaitMail()
			msg := box.all()[i]
			if msg.Subject != tt.subject {
				t.Errorf("тема %q", msg.Subject)
			}
			for _, s := range tt.want {
				if !strings.Contains(msg.Text, s) || !strings.Contains(msg.HTML, s) {
					t.Errorf("в письме нет %q", s)
				}
			}
		})
	}
}

func TestSubscriptionMailsAfterExtension(t *testing.T) {
	e, box := withMail(t)
	u := e.makeUser("user@example.com")
	ctx := context.Background()
	now := time.Now()

	steps := []struct {
		name string
		paid time.Duration // срок от now
		at   time.Duration // момент проверки от now
		want int
	}{
		{"первое предупреждение", 48 * time.Hour, 0, 1},
		{"тот же срок — не повторяем", 48 * time.Hour, time.Hour, 0},
		{"продлили, срок снова подходит к концу — новое предупреждение", 30 * 24 * time.Hour, 28 * 24 * time.Hour, 1},
		{"срок вышел — письмо об окончании", 30 * 24 * time.Hour, 30*24*time.Hour + time.Minute, 1},
	}
	total := 0
	for _, s := range steps {
		paidIn(e, u.ID, now, dur(s.paid))
		n, err := e.app.SendSubscriptionMails(ctx, now.Add(s.at))
		if err != nil || n != s.want {
			t.Fatalf("%s: отправлено %d, err %v", s.name, n, err)
		}
		total += n
	}
	if got := sentSubjects(e, box, "user@example.com"); len(got) != total {
		t.Errorf("писем %d, ждали %d: %q", len(got), total, got)
	}
}

func TestSubscriptionMailsWithoutMailer(t *testing.T) {
	e := newEnv(t)
	u := e.makeUser("user@example.com")
	now := time.Now()
	paidIn(e, u.ID, now, dur(48*time.Hour))

	if n, err := e.app.SendSubscriptionMails(context.Background(), now); n != 0 || err != nil {
		t.Fatalf("без почты отправлено %d, err %v", n, err)
	}
	// почту настроили позже — письмо ещё уйдёт: без почты отметка не ставилась
	box := &mailbox{}
	e.app.SetMailer(box)
	if n, _ := e.app.SendSubscriptionMails(context.Background(), now); n != 1 {
		t.Errorf("после настройки почты отправлено %d", n)
	}
}
