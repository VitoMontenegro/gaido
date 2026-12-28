package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

var contactKeys = []string{"phone", "email", "telegram", "whatsapp", "viber", "instagram", "facebook", "website"}

// contactChannels повертає назви заповнених контактів без їхніх значень.
func contactChannels(values map[string]string) []string {
	out := []string{}
	for _, key := range contactKeys {
		if strings.TrimSpace(values[key]) != "" {
			out = append(out, key)
		}
	}
	return out
}

// maskContacts прибирає контакти з відкритої відповіді й лишає contact_channels.
func maskContacts(dto map[string]any) {
	values := map[string]string{}
	for _, key := range contactKeys {
		if v, ok := dto[key].(string); ok {
			values[key] = v
		}
		delete(dto, key)
	}
	dto["contact_channels"] = contactChannels(values)
	if rides, ok := dto["rides"].([]map[string]any); ok {
		for _, ride := range rides {
			maskContacts(ride)
		}
	}
}

func organizerContacts(o *tour.Organizer) map[string]string {
	return map[string]string{
		"phone": o.Phone, "email": o.Email, "telegram": o.Telegram,
		"viber": o.Viber, "whatsapp": o.Whatsapp, "website": o.Website,
	}
}

// RevealContacts видає контакти одного профілю за кнопкою «Показати контакти».
// Ліміт на IP не дає вивантажити базу перебором.
func (h *Handlers) RevealContacts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type string `json:"type"`
		ID   int64  `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.ID <= 0 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	switch req.Type {
	case "guide", "tour", "carrier", "ride", "provider", "job", "classified":
	default:
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	if isLikelyBotUA(r.UserAgent()) {
		response.Error(w, r, apperrors.ErrForbidden)
		return
	}
	if middleware.UserIDFromContext(r.Context()) == 0 && h.contactsNeedLogin(r, req.Type, req.ID) {
		response.Error(w, r, apperrors.ErrUnauthorized)
		return
	}
	target := req.Type + ":" + strconv.FormatInt(req.ID, 10)
	if ok, retryAfter := middleware.AllowContactReveal(r, target, h.Cfg.TrustProxy); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		response.Error(w, r, apperrors.New("RATE_LIMITED", "Too many requests, try again later", http.StatusTooManyRequests))
		return
	}
	values := h.contactsFor(r, req.Type, req.ID)
	if values == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	out := map[string]string{}
	for _, key := range contactChannels(values) {
		out[key] = strings.TrimSpace(values[key])
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, r, http.StatusOK, out)
}

// contactsNeedLogin — контакти перевізника та його рейсів гостю не віддаються.
func (h *Handlers) contactsNeedLogin(r *http.Request, kind string, id int64) bool {
	switch kind {
	case "carrier", "ride":
		return true
	case "provider":
		// Провайдер без послуг — це лише перевізник: у providers могли лишитися його контакти.
		only, err := h.Carriers.IsCarrierOnly(r.Context(), id)
		return err != nil || only
	}
	return false
}

// contactsFor повертає nil, якщо профіль не опублікований або контакти закриті.
func (h *Handlers) contactsFor(r *http.Request, kind string, id int64) map[string]string {
	ctx := r.Context()
	uid := middleware.UserIDFromContext(ctx)
	switch kind {
	case "guide":
		g, err := h.Guides.GetByID(ctx, id)
		if err != nil || !guideVisiblePublicly(g) {
			return nil
		}
		c := h.guideDTOWithContacts(ctx, g).Contacts
		if !c.Visible {
			return nil
		}
		return map[string]string{
			"phone": c.Phone, "email": c.Email, "telegram": c.Telegram, "whatsapp": c.Whatsapp, "viber": c.Viber,
		}
	case "tour":
		t, err := h.Tours.GetTour(ctx, id)
		if err != nil || t == nil {
			return nil
		}
		if public, err := h.Tours.IsPublic(ctx, t.ID); err != nil || (!public && !h.isTourOwnerOrAdmin(r, t)) {
			return nil
		}
		o, err := h.Tours.GetOrganizerByID(ctx, t.OrganizerID)
		if err != nil || o == nil {
			return nil
		}
		return organizerContacts(o)
	case "carrier":
		p, err := h.Carriers.GetProfileByProviderID(ctx, id)
		if err != nil || p == nil || p.Status == domain.CarrierStatusSuspended {
			return nil
		}
		return map[string]string{
			"phone": p.Phone, "email": p.Email, "telegram": p.Telegram, "whatsapp": p.Whatsapp, "viber": p.Viber,
		}
	case "ride":
		t, err := h.Transport.GetByID(ctx, id)
		if err != nil || t == nil || t.Status != domain.TransportListingPublished {
			return nil
		}
		values := map[string]string{
			"phone": t.Phone, "email": t.Email, "telegram": t.Telegram, "whatsapp": t.Whatsapp, "viber": t.Viber,
		}
		// Контакти профілю головніші; контакти з форми рейсу лише заповнюють пропуски.
		p, err := h.Carriers.GetProfileByProviderID(ctx, t.ProviderID)
		if err != nil {
			return nil
		}
		if p != nil {
			for key, v := range map[string]string{
				"phone": p.Phone, "email": p.Email, "telegram": p.Telegram, "whatsapp": p.Whatsapp, "viber": p.Viber,
			} {
				if v != "" {
					values[key] = v
				}
			}
		}
		return values
	case "provider":
		p, err := h.Providers.GetProviderByID(ctx, id)
		if err != nil || p == nil || p.Status == domain.ProviderStatusBlocked {
			return nil
		}
		owner := p.UserID > 0 && uid == p.UserID
		if !owner {
			if p.Status != domain.ProviderStatusVerified && p.Status != domain.ProviderStatusModeration {
				return nil
			}
			if paid, _ := h.Settings.GetBool(ctx, "guide_placement_payments_enabled", false); paid {
				if active, _ := h.Providers.HasActiveSubscription(ctx, p.ID); !active {
					return nil
				}
			}
		}
		return map[string]string{
			"phone": p.Phone, "email": p.Email, "telegram": p.Telegram, "whatsapp": p.Whatsapp, "viber": p.Viber,
			"instagram": p.Instagram, "facebook": p.Facebook, "website": p.Website,
		}
	case "job":
		j, err := h.Jobs.GetForReveal(ctx, id, uid)
		if err != nil || j == nil {
			return nil
		}
		owner := uid > 0 && uid == j.OwnerUserID
		if paid, _ := h.Settings.GetBool(ctx, "guide_placement_payments_enabled", false); paid && !owner && !j.HasSubscription {
			return nil
		}
		return jobContacts(j)
	case "classified":
		c, err := h.Classifieds.GetForReveal(ctx, uid, id)
		if err != nil || c == nil {
			return nil
		}
		return listingContacts(c.ContactText, c.ContactURL)
	}
	return nil
}
