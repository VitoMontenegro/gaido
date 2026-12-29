package handlers

import (
	"context"
	"slices"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

// authEntryQuery позначає перехід одразу після листа чи OAuth: сторінка кабінету
// спершу веде людину туди, звідки вона пішла входити, а вже потім показує кабінет.
// Профіль гіда з цією позначкою після першого збереження відкриває кабінет.
const authEntryQuery = "?entry=auth"

// registerCabinetURL — кабінет ролі, обраної під час реєстрації. Розділ задає роль,
// лише мандрівник (пасажир, користувач) лишається там, де реєструвався.
// Сама роль доступу не дає: ROLE_CARRIER і ROLE_PROVIDER видає збереження профілю.
func (h *Handlers) registerCabinetURL(ctx context.Context, origin, role string, userID int64, roles []string) string {
	origin = strings.TrimRight(origin, "/")
	base := authAPIBase(origin)
	switch role {
	case domain.RegisterRoleGuide:
		if slices.Contains(roles, domain.RoleGuide) {
			return base + "/svit/account/guide"
		}
		return base + "/svit/account/guide/profile" + authEntryQuery
	case domain.RegisterRoleOrganizer:
		if h.isOrganizer(ctx, userID) {
			return base + "/svit/account/tours"
		}
		return base + "/svit/account/tours/profile"
	case domain.RegisterRoleCarrier:
		if slices.Contains(roles, domain.RoleCarrier) {
			return base + "/vezu/account/rides"
		}
		return base + "/vezu/account/carrier"
	case domain.RegisterRoleProvider:
		return base + "/servis/account/provider"
	default:
		if origin == base {
			origin = base + "/svit"
		}
		return origin + "/account" + authEntryQuery
	}
}

// loginLandingURL — куди веде вхід через Google чи Facebook. Без обраної ролі фахівець
// потрапляє в кабінет розділу, з якого входив, решта — на головну розділу.
func (h *Handlers) loginLandingURL(ctx context.Context, origin, role string, u *domain.User) string {
	if role != "" {
		return h.registerCabinetURL(ctx, origin, role, u.ID, u.Roles)
	}
	origin = strings.TrimRight(origin, "/")
	has := func(r string) bool { return slices.Contains(u.Roles, r) }
	professional := false
	switch strings.TrimPrefix(origin, authAPIBase(origin)) {
	case "/svit":
		professional = has(domain.RoleGuide) || h.isOrganizer(ctx, u.ID)
	case "/vezu":
		professional = has(domain.RoleCarrier)
	case "/servis":
		professional = has(domain.RoleProvider)
	}
	if professional && !has(domain.RoleAdmin) && !has(domain.RoleModerator) {
		return origin + "/account" + authEntryQuery
	}
	return origin + "/"
}

// signupLandingURL — куди веде щойно створений через OAuth акаунт: фахівець починає з профілю.
func (h *Handlers) signupLandingURL(ctx context.Context, origin, role string, userID int64) string {
	if role == "" {
		return strings.TrimRight(origin, "/") + "/"
	}
	return h.registerCabinetURL(ctx, origin, role, userID, nil)
}

func (h *Handlers) isOrganizer(ctx context.Context, userID int64) bool {
	if h.Tours == nil {
		return false
	}
	o, err := h.Tours.GetOrganizerByUserID(ctx, userID)
	return err == nil && o != nil
}

// grantGuide створює профіль гіда новому акаунту й видає роль. Якщо щось не вдалося,
// роль не видається: її додасть збереження профілю в кабінеті.
func (h *Handlers) grantGuide(ctx context.Context, userID int64, first, last, login string) bool {
	if err := h.createGuideProfileTx(ctx, userID, first, last, login); err != nil {
		h.Log.Warn("guide profile creation failed", "user_id", userID, "error", err)
		return false
	}
	if err := h.Users.AddRole(ctx, userID, domain.RoleGuide); err != nil {
		h.Log.Warn("guide role after profile failed", "user_id", userID, "error", err)
		return false
	}
	return true
}
