// Package expiry нагадує про завершення терміну записів і архівує прострочені.
package expiry

import (
	"context"
	"errors"
	"log/slog"

	"github.com/vitomonte/experts-tourister/internal/domain"
	mailsvc "github.com/vitomonte/experts-tourister/internal/service/mail"
)

// Kind — вид записів із терміном (вакансії, далі оголошення форуму).
type Kind struct {
	Name string
	// Claim атомарно позначає один запис нагаданим і створює сповіщення власнику; nil — більше немає.
	Claim   func(ctx context.Context) (*domain.ExpiryReminder, error)
	Archive func(ctx context.Context) (int64, error)
	Letter  func(m domain.ExpiryReminder) mailsvc.Letter
}

type Service struct {
	Kinds []Kind
	Log   *slog.Logger
	// Notified — сповіщення вже в БД, лишилося оновити лічильник у відкритих вкладках.
	Notified func(ctx context.Context, userID int64)
	SendMail func(ctx context.Context, to string, letter mailsvc.Letter) error
}

// Run виконує один прохід. Повторний або паралельний запуск другого нагадування не створює.
func (s *Service) Run(ctx context.Context) {
	for _, k := range s.Kinds {
		if n, err := k.Archive(ctx); err != nil {
			s.Log.Warn("expired listings archiving failed", "kind", k.Name, "error", err)
		} else if n > 0 {
			s.Log.Info("expired listings archived", "kind", k.Name, "count", n)
		}
		s.remind(ctx, k)
	}
}

// remind не повторює невдалий лист: він міг дійти, а сповіщення в кабінеті вже є.
// Після збою пошти решта записів чекає наступного проходу, щоб не втратити й їхні листи.
func (s *Service) remind(ctx context.Context, k Kind) {
	for ctx.Err() == nil {
		m, err := k.Claim(ctx)
		if err != nil {
			s.Log.Warn("expiry reminder failed", "kind", k.Name, "error", err)
			return
		}
		if m == nil {
			return
		}
		s.Notified(ctx, m.UserID)
		if m.Email == "" {
			continue
		}
		err = s.SendMail(ctx, m.Email, k.Letter(*m))
		if err != nil && !errors.Is(err, mailsvc.ErrNotConfigured) {
			s.Log.Warn("expiry reminder mail failed", "kind", k.Name, "id", m.ID, "error", err)
			return
		}
	}
}
