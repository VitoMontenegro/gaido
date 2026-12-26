package handlers

import (
	"context"
	"strings"
	"time"

	mailsvc "github.com/vitomonte/experts-tourister/internal/service/mail"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

func (h *Handlers) sendMailAsync(to string, letter mailsvc.Letter, tag string) {
	if h.Mail == nil || strings.TrimSpace(to) == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := h.Mail.SendHTML(ctx, to, letter.Subject, letter.Text, letter.HTML); err != nil && err != mailsvc.ErrNotConfigured {
			h.Log.Warn("tour mail failed", "tag", tag, "to", to, "err", err)
		}
	}()
}

// emailTourSubmitted надсилає листи адміністраторам та організатору при відправці туру на модерацію.
func (h *Handlers) emailTourSubmitted(o *tour.Organizer, tourID int64, tourTitle string) {
	if h.Mail == nil || o == nil {
		return
	}
	orgName := o.Name
	orgEmail := strings.TrimSpace(o.Email)
	orgUserID := o.UserID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()

		// Лист адміністраторам
		if ids, err := h.Users.ListAdminIDs(ctx); err == nil {
			adminLetter := mailsvc.TourSubmittedAdminLetter(orgName, tourTitle, tourID)
			sent := map[string]bool{}
			for _, id := range ids {
				u, err := h.Users.GetByID(ctx, id)
				if err != nil || u == nil {
					continue
				}
				addr := strings.ToLower(strings.TrimSpace(u.Email))
				if addr == "" || sent[addr] {
					continue
				}
				sent[addr] = true
				if err := h.Mail.SendHTML(ctx, addr, adminLetter.Subject, adminLetter.Text, adminLetter.HTML); err != nil && err != mailsvc.ErrNotConfigured {
					h.Log.Warn("tour submit admin mail failed", "to", addr, "err", err)
				}
			}
		}

		// Лист-підтвердження організатору
		if orgEmail == "" && orgUserID > 0 {
			if u, err := h.Users.GetByID(ctx, orgUserID); err == nil && u != nil {
				orgEmail = strings.TrimSpace(u.Email)
			}
		}
		if orgEmail != "" {
			orgLetter := mailsvc.TourSubmittedOrganizerLetter(orgName, tourTitle, tourID)
			if err := h.Mail.SendHTML(ctx, orgEmail, orgLetter.Subject, orgLetter.Text, orgLetter.HTML); err != nil && err != mailsvc.ErrNotConfigured {
				h.Log.Warn("tour submit organizer mail failed", "to", orgEmail, "err", err)
			}
		}
	}()
}

// emailTourInquiryCreated надсилає лист організатору про нову заявку на тур.
func (h *Handlers) emailTourInquiryCreated(in *tour.Inquiry) {
	if h.Mail == nil || in == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var to string
		if org, err := h.Tours.GetOrganizerByID(ctx, in.OrganizerID); err == nil && org != nil {
			to = strings.TrimSpace(org.Email)
		}
		if to == "" && in.OrganizerUserID > 0 {
			if u, err := h.Users.GetByID(ctx, in.OrganizerUserID); err == nil && u != nil {
				to = strings.TrimSpace(u.Email)
			}
		}
		if to == "" {
			return
		}
		var contacts []string
		if in.Phone != "" {
			contacts = append(contacts, in.Phone)
		}
		if in.Telegram != "" {
			contacts = append(contacts, "Telegram: "+in.Telegram)
		}
		dateRange := in.StartDate.Format("02.01.2006") + "–" + in.EndDate.Format("02.01.2006")
		letter := mailsvc.TourInquiryNewOrganizerLetter(
			in.OrganizerName, in.TouristName, in.TourTitle, dateRange, in.PartySize, strings.Join(contacts, " · "), in.ID,
		)
		if err := h.Mail.SendHTML(ctx, to, letter.Subject, letter.Text, letter.HTML); err != nil && err != mailsvc.ErrNotConfigured {
			h.Log.Warn("tour inquiry organizer mail failed", "to", to, "err", err)
		}
	}()
}

// emailTourInquiryConfirmed надсилає лист мандрівнику про підтвердження заявки.
func (h *Handlers) emailTourInquiryConfirmed(in *tour.Inquiry) {
	if h.Mail == nil || in == nil {
		return
	}
	to := strings.TrimSpace(in.TouristEmail)
	dateRange := in.StartDate.Format("02.01.2006") + "–" + in.EndDate.Format("02.01.2006")
	letter := mailsvc.TourInquiryConfirmedTouristLetter(
		in.TouristName, in.OrganizerPublicName, in.TourTitle, dateRange, in.PartySize, in.ID,
	)
	if to != "" {
		h.sendMailAsync(to, letter, "tour_inquiry_confirmed")
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if u, err := h.Users.GetByID(ctx, in.TouristUserID); err == nil && u != nil && strings.TrimSpace(u.Email) != "" {
			if err := h.Mail.SendHTML(ctx, strings.TrimSpace(u.Email), letter.Subject, letter.Text, letter.HTML); err != nil && err != mailsvc.ErrNotConfigured {
				h.Log.Warn("tour inquiry confirmed mail failed", "to", u.Email, "err", err)
			}
		}
	}()
}
