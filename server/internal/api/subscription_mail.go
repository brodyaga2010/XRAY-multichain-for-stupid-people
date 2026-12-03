package api

import (
	"context"
	"strings"
	"time"

	"xraypanel/internal/store"
)

// Письма о сроке подписки: «скоро закончится» и «закончилась». Каждое — один раз на срок: продление
// меняет срок, и о новом сроке письма придут снова (store.subscription_mails).
const (
	// subscriptionSoonBefore — за сколько до конца предупреждать.
	subscriptionSoonBefore = 3 * 24 * time.Hour
	// subscriptionSoonMin — если до конца меньше, напоминание уже не шлём: скоро придёт письмо об окончании.
	subscriptionSoonMin = time.Hour
	// subscriptionExpiredWindow — об окончаниях давнее этого не пишем (первый запуск, долгий простой кабинета).
	subscriptionExpiredWindow = 2 * 24 * time.Hour
)

// SendSubscriptionMails отправляет письма о сроке подписки на момент now; возвращает, сколько отправлено.
// Отметка ставится до отправки: письмо может потеряться, но не придёт дважды.
// Ошибка у одного пользователя не мешает остальным; возвращается первая.
func (a *App) SendSubscriptionMails(ctx context.Context, now time.Time) (int, error) {
	if a.mailer == nil {
		return 0, nil
	}
	batches := []struct {
		kind     string
		from, to time.Time
		letter   func(u *store.User) (subject, intro, outro string)
	}{
		{store.SubscriptionMailSoon, now.Add(subscriptionSoonMin), now.Add(subscriptionSoonBefore), soonLetter},
		{store.SubscriptionMailExpired, now.Add(-subscriptionExpiredWindow), now, expiredLetter},
	}
	var (
		sent     int
		firstErr error
	)
	fail := func(err error) {
		if firstErr == nil {
			firstErr = err
		}
	}
	for _, b := range batches {
		users, err := a.st.UsersForSubscriptionMail(ctx, b.kind, b.from, b.to)
		if err != nil {
			fail(err)
			continue
		}
		for i := range users {
			u := &users[i]
			if err := a.st.MarkSubscriptionMail(ctx, u.ID, b.kind); err != nil {
				a.log.Warn("письмо о подписке не отправлено", "user_id", u.ID, "kind", b.kind, "error", err)
				fail(err)
				continue
			}
			subject, intro, outro := b.letter(u)
			a.sendMail(a.letter(u.Email, subject, intro, "Открыть кабинет",
				strings.TrimRight(a.cfg.PublicBaseURL, "/")+"/", outro))
			sent++
		}
	}
	return sent, firstErr
}

// paidDate — дата окончания срока для письма (часовой пояс сервера).
func paidDate(u *store.User) string { return u.PaidUntil.Local().Format("02.01.2006") }

func soonLetter(u *store.User) (subject, intro, outro string) {
	return "Подписка скоро закончится",
		"Ваша подписка на VPN действует до " + paidDate(u) + " включительно. Чтобы VPN не отключился, продлите её заранее.",
		"Продлить подписку можно у администратора. Если уже продлили — просто удалите письмо."
}

func expiredLetter(u *store.User) (subject, intro, outro string) {
	return "Подписка закончилась",
		"Срок подписки закончился " + paidDate(u) + ", VPN отключён. После продления он заработает сам — настраивать заново ничего не нужно.",
		"Продлить подписку можно у администратора."
}
