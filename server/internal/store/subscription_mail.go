package store

import (
	"context"
	"time"
)

// Письма о сроке подписки.
const (
	SubscriptionMailSoon    = "soon"    // подписка скоро закончится
	SubscriptionMailExpired = "expired" // подписка закончилась
)

// UsersForSubscriptionMail — подтверждённые пользователи, у которых срок подписки в (from, to],
// а письма kind об этом сроке ещё не было.
func (q *Queries) UsersForSubscriptionMail(ctx context.Context, kind string, from, to time.Time) ([]User, error) {
	rows, err := q.db.QueryContext(ctx, "SELECT "+userCols+` FROM users WHERE status = ?
		AND paid_until IS NOT NULL AND paid_until > ? AND paid_until <= ?
		AND NOT EXISTS (SELECT 1 FROM subscription_mails m
			WHERE m.user_id = users.id AND m.kind = ? AND m.paid_until = users.paid_until) ORDER BY id`,
		UserApproved, formatTime(from), formatTime(to), kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

// MarkSubscriptionMail запоминает, что письмо kind о текущем сроке пользователя отправлено.
// Срок копируется из users как есть — так он точно совпадёт при проверке. Повторная отметка — не ошибка.
func (q *Queries) MarkSubscriptionMail(ctx context.Context, userID int64, kind string) error {
	_, err := q.db.ExecContext(ctx, `INSERT OR IGNORE INTO subscription_mails (user_id, kind, paid_until, sent_at)
		SELECT id, ?, paid_until, ? FROM users WHERE id = ? AND paid_until IS NOT NULL`,
		kind, formatTime(Now()), userID)
	return err
}
