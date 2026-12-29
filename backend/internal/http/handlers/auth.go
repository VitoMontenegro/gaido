package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/auth"
	"github.com/vitomonte/experts-tourister/internal/auth/password"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/impersonate"
)

var (
	emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

// asGuide — реєстрація гіда новим полем role або старим as_guide.
func (r registerReq) asGuide() bool {
	return r.AsGuide || r.Role == domain.RegisterRoleGuide
}

func validateRegisterReq(req registerReq) error {
	firstName := strings.TrimSpace(req.FirstName)
	lastName := strings.TrimSpace(req.LastName)
	switch {
	case req.Email == "":
		return apperrors.New("VALIDATION_ERROR", "email is required", 400)
	case !emailRe.MatchString(req.Email):
		return apperrors.New("VALIDATION_ERROR", "invalid email format", 400)
	case utf8.RuneCountInString(req.Password) < 8:
		return apperrors.New("VALIDATION_ERROR", "password must be at least 8 characters", 400)
	case firstName == "":
		return apperrors.New("VALIDATION_ERROR", "first_name is required", 400)
	case lastName == "":
		return apperrors.New("VALIDATION_ERROR", "last_name is required", 400)
	case !req.AcceptPrivacy:
		return apperrors.New("VALIDATION_ERROR", "privacy policy must be accepted", 400)
	case req.Role != "" && !domain.IsRegisterRole(req.Role):
		return apperrors.New("VALIDATION_ERROR", "unknown role", 400)
	case req.AsGuide && req.Role != "" && req.Role != domain.RegisterRoleGuide:
		return apperrors.New("VALIDATION_ERROR", "role conflicts with as_guide", 400)
	case req.asGuide() && !req.AcceptPlacementRules:
		return apperrors.New("VALIDATION_ERROR", "placement rules must be accepted", 400)
	case !req.asGuide() && !req.AcceptSiteRules:
		return apperrors.New("VALIDATION_ERROR", "site rules must be accepted", 400)
	default:
		return nil
	}
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "invalid JSON body", 400))
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	if err := validateRegisterReq(req); err != nil {
		response.Error(w, r, err)
		return
	}
	hash, err := password.Hash(req.Password)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if u, err := h.Users.GetByEmail(r.Context(), req.Email); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	} else if u != nil {
		response.Error(w, r, apperrors.New("EMAIL_ALREADY_EXISTS", "email already registered", 409))
		return
	}
	origin := h.resolveAuthOrigin(r, req.ReturnOrigin)
	payload, err := json.Marshal(domain.RegisterEmailPayload{
		PasswordHash:         hash,
		FirstName:            req.FirstName,
		LastName:             req.LastName,
		AsGuide:              req.asGuide(),
		Role:                 req.Role,
		AcceptPrivacy:        req.AcceptPrivacy,
		AcceptSiteRules:      req.AcceptSiteRules,
		AcceptPlacementRules: req.AcceptPlacementRules,
		Origin:               origin,
	})
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	plain, exp, err := h.storeEmailToken(r.Context(), req.Email, domain.EmailPurposeRegister, payload, 24*time.Hour)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	link := authAPIBase(origin) + "/api/v1/auth/register/confirm?token=" + plain
	if err := h.sendAuthMail(r.Context(), req.Email, "Підтвердіть реєстрацію на Gaido", registerMailBody(link)); err != nil {
		response.Error(w, r, err)
		return
	}
	out := map[string]any{"email": req.Email, "expires_in": int(time.Until(exp).Seconds())}
	if h.devTokenEnabled() {
		out["dev_token"] = plain
		h.Log.Info("register confirmation token", "email", req.Email, "dev_token", plain)
	}
	response.JSON(w, r, 200, out)
}
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	req.Login = strings.TrimSpace(req.Login)
	blocked, retryAfter := middleware.LoginRateLimitBlocked(r, req.Login, h.Cfg.TrustProxy)
	if blocked {
		if retryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		}
		response.Error(w, r, apperrors.ErrRateLimited)
		return
	}
	u, err := h.Users.GetByLoginOrEmail(r.Context(), req.Login)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if u == nil || !u.HasPassword() {
		middleware.RecordFailedLogin(r, req.Login, h.Cfg.TrustProxy)
		response.Error(w, r, apperrors.ErrInvalidCredentials)
		return
	}
	okPw, err := password.Verify(req.Password, *u.PasswordHash)
	if err != nil || !okPw {
		middleware.RecordFailedLogin(r, req.Login, h.Cfg.TrustProxy)
		response.Error(w, r, apperrors.ErrInvalidCredentials)
		return
	}
	h.WriteTokens(w, r, u.ID, u.Roles)
}
func (h *Handlers) issueSession(w http.ResponseWriter, r *http.Request, userID int64, roles []string) (string, error) {
	access, _, err := h.JWT.GenerateAccessToken(userID, roles)
	if err != nil {
		return "", err
	}
	plain, hash, exp, err := h.JWT.NewRefreshToken()
	if err != nil {
		return "", err
	}
	if err := h.Users.SaveRefreshToken(r.Context(), userID, hash, exp); err != nil {
		return "", err
	}
	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    plain,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   !h.Cfg.IsDevelopment(),
		Expires:  exp,
	}
	if h.Cfg.CookieDomain != "" {
		cookie.Domain = h.Cfg.CookieDomain
	}
	http.SetCookie(w, cookie)
	return access, nil
}

func (h *Handlers) WriteTokens(w http.ResponseWriter, r *http.Request, userID int64, roles []string) {
	access, err := h.issueSession(w, r, userID, roles)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	writeAccessToken(w, r, access, userID, roles)
}

func writeAccessToken(w http.ResponseWriter, r *http.Request, access string, userID int64, roles []string) {
	response.JSON(w, r, 200, map[string]any{"access_token": access, "user_id": userID, "roles": roles})
}

func (h *Handlers) clearRefreshCookie(w http.ResponseWriter) {
	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   !h.Cfg.IsDevelopment(),
	}
	if h.Cfg.CookieDomain != "" {
		cookie.Domain = h.Cfg.CookieDomain
	}
	http.SetCookie(w, cookie)
}
func (h *Handlers) refreshNoSession(w http.ResponseWriter, r *http.Request) {
	h.clearRefreshCookie(w)
	response.JSON(w, r, 200, map[string]any{"authenticated": false})
}
func (h *Handlers) Refresh(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("refresh_token")
	if err != nil || c.Value == "" {
		h.refreshNoSession(w, r)
		return
	}
	hash := auth.HashToken(c.Value)
	userID, exp, err := h.Users.GetRefreshToken(r.Context(), hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		// A database failure is not a logout: keep the cookie.
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if err != nil || time.Now().After(exp) {
		h.refreshNoSession(w, r)
		return
	}
	u, err := h.Users.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if u == nil {
		h.refreshNoSession(w, r)
		return
	}
	if !refreshRotationDue(exp, h.JWT.RefreshTTL) {
		access, _, err := h.JWT.GenerateAccessToken(u.ID, u.Roles)
		if err != nil {
			response.Error(w, r, apperrors.ErrInternal)
			return
		}
		writeAccessToken(w, r, access, u.ID, u.Roles)
		return
	}
	// The new token is saved before the old one is retired: a failure in between must not end the session.
	access, err := h.issueSession(w, r, u.ID, u.Roles)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if err := h.Users.RetireRefreshToken(r.Context(), userID, hash); err != nil {
		h.Log.Warn("retire refresh token", "err", err)
	}
	writeAccessToken(w, r, access, u.ID, u.Roles)
}

// refreshRotationAge: the cookie is replaced once a day, not on every page load,
// so a reload that aborts the response normally has no new cookie to lose.
const refreshRotationAge = 24 * time.Hour

// refreshRotationDue derives the token age from its expiry. A retired token has
// minutes left, so it always gets a replacement.
func refreshRotationDue(exp time.Time, ttl time.Duration) bool {
	return ttl-time.Until(exp) >= min(refreshRotationAge, ttl/2)
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("refresh_token"); err == nil {
		_ = h.Users.DeleteRefreshToken(r.Context(), auth.HashToken(c.Value))
	}
	h.clearRefreshCookie(w)
	response.JSON(w, r, 200, map[string]string{"status": "ok"})
}
func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserIDFromContext(r.Context())
	u, err := h.Users.GetByID(r.Context(), uid)
	if err != nil || u == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	out := accountUserJSON(u)
	if info := impersonate.FromContext(r.Context()); info != nil {
		actorLogin := ""
		if actor, err := h.Users.GetByID(r.Context(), info.ActorID); err == nil && actor != nil {
			actorLogin = actor.Login
		}
		out["impersonation"] = map[string]any{
			"active":       true,
			"actor_id":     info.ActorID,
			"actor_login":  actorLogin,
			"guide_id":     info.GuideID,
			"display_name": info.GuideName,
		}
	}
	response.JSON(w, r, 200, out)
}

func accountUserJSON(u *domain.User) map[string]any {
	return map[string]any{
		"id":           u.ID,
		"email":        u.Email,
		"login":        u.Login,
		"first_name":   u.FirstName,
		"last_name":    u.LastName,
		"avatar_url":   u.AvatarURL,
		"roles":        u.Roles,
		"has_password": u.HasPassword(),
	}
}

func (h *Handlers) UpdateAccountProfile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	uid := middleware.UserIDFromContext(r.Context())
	if err := h.Users.UpdateProfile(r.Context(), uid, strings.TrimSpace(req.FirstName), strings.TrimSpace(req.LastName)); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	u, err := h.Users.GetByID(r.Context(), uid)
	if err != nil || u == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	response.JSON(w, r, 200, accountUserJSON(u))
}
func (h *Handlers) UpdateAccountAvatar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	avatar := strings.TrimSpace(req.AvatarURL)
	if len(avatar) > 500 {
		response.Error(w, r, apperrors.ErrValidation)
		return
	}
	uid := middleware.UserIDFromContext(r.Context())
	if err := h.Users.UpdateAvatar(r.Context(), uid, avatar); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	u, err := h.Users.GetByID(r.Context(), uid)
	if err != nil || u == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	response.JSON(w, r, 200, accountUserJSON(u))
}
func (h *Handlers) ChangeAccountPassword(w http.ResponseWriter, r *http.Request) {
	if impersonate.FromContext(r.Context()) != nil {
		response.Error(w, r, apperrors.ErrForbidden)
		return
	}
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "invalid JSON body", 400))
		return
	}
	uid := middleware.UserIDFromContext(r.Context())
	u, err := h.Users.GetByID(r.Context(), uid)
	if err != nil || u == nil {
		response.Error(w, r, apperrors.ErrNotFound)
		return
	}
	if !u.HasPassword() {
		response.Error(w, r, apperrors.ErrNoPassword)
		return
	}
	if strings.TrimSpace(req.CurrentPassword) == "" {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "current password is required", 400))
		return
	}
	if utf8.RuneCountInString(req.NewPassword) < 8 {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "password must be at least 8 characters", 400))
		return
	}
	if req.CurrentPassword == req.NewPassword {
		response.Error(w, r, apperrors.New("VALIDATION_ERROR", "new password must differ", 400))
		return
	}
	ok, err := password.Verify(req.CurrentPassword, *u.PasswordHash)
	if err != nil || !ok {
		response.Error(w, r, apperrors.New("INVALID_CURRENT_PASSWORD", "current password is incorrect", 400))
		return
	}
	hash, err := password.Hash(req.NewPassword)
	if err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	if err := h.Users.UpdatePassword(r.Context(), u.ID, hash); err != nil {
		response.Error(w, r, apperrors.ErrInternal)
		return
	}
	response.JSON(w, r, 200, map[string]string{"status": "ok"})
}
