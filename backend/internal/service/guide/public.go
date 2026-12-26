package guide

import (
	"context"
	"strings"
	"time"

	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
)

type DocumentChecker interface {
	HasDocument(ctx context.Context, guideID int64, docType string) (bool, error)
}

type SubscriptionChecker interface {
	GetActiveSubscription(ctx context.Context, guideID int64) (*domain.GuideSubscription, error)
}

func BuildPublicGuideDTO(g *domain.GuideProfile, sub *domain.GuideSubscription, hasLicense bool, requireSubscription bool) domain.PublicGuideDTO {
	dto := domain.PublicGuideDTO{
		ID:          g.ID,
		Slug:        g.WebsiteSlug,
		DisplayName: PublicName(g),
		GuideType:   g.GuideType,
		About:       domain.PublicGuideAbout(g.About),
		AvatarURL:   g.AvatarURL,
		RatingAvg:   g.RatingAvg,
		RatingCount: g.RatingCount,
		Status:      g.Status,
		Contacts:    domain.ContactsDTO{Visible: false},
	}

	if badge := typeBadge(g.GuideType, hasLicense); badge != "" {
		dto.TypeBadge = &badge
	}

	if contactsVisible(g, sub, requireSubscription) {
		dto.Contacts = domain.ContactsDTO{
			Visible:                true,
			Phone:                  g.Phone,
			Email:                  g.Email,
			Telegram:               g.Telegram,
			Whatsapp:               g.Whatsapp,
			Viber:                  g.Viber,
			ResponseHours:          g.ResponseHours,
			PreferredContactMethod: g.PreferredContactMethod,
		}
	}
	return dto
}

// PublicName — імʼя гіда для відвідувачів, прізвище скорочене до літери.
func PublicName(g *domain.GuideProfile) string {
	if g == nil {
		return ""
	}
	if name := strings.TrimSpace(g.PublicName); name != "" {
		return name
	}
	return identity.PublicName(g.FirstName, g.LastName, g.DisplayName)
}

func CatalogStatus(_ string, hasLicense bool) string {
	if hasLicense {
		return "confirmed"
	}
	return "companion"
}

func GuideTypeForDocument(docType string) string {
	if docType == domain.DocTypeEntertainerLicense {
		return domain.GuideTypeEntertainer
	}
	return domain.GuideTypeGuide
}

func OppositeDocumentType(docType string) string {
	if docType == domain.DocTypeEntertainerLicense {
		return domain.DocTypeGuideLicense
	}
	return domain.DocTypeEntertainerLicense
}

func BuildGuideAccountProfile(g *domain.GuideProfile, hasLicense bool) domain.GuideAccountProfile {
	public := BuildPublicGuideDTO(g, nil, hasLicense, true)
	return domain.GuideAccountProfile{
		GuideProfile:  *g,
		TypeBadge:     public.TypeBadge,
		HasLicense:    hasLicense,
		CatalogStatus: CatalogStatus(g.GuideType, hasLicense),
	}
}

func typeBadge(guideType string, hasLicense bool) string {
	if hasLicense {
		if guideType == domain.GuideTypeEntertainer {
			return "Конферансьє"
		}
		return "Гід"
	}
	return "компаньйон (турлідер)"
}

func contactsVisible(g *domain.GuideProfile, sub *domain.GuideSubscription, requireSubscription bool) bool {
	if g.Status != domain.GuideStatusActive {
		return false
	}
	if g.Status == domain.GuideStatusBlocked || g.Status == domain.GuideStatusSuspended {
		return false
	}
	if !requireSubscription {
		return true
	}
	if sub == nil || sub.Status != domain.SubscriptionActive {
		return false
	}
	if sub.ExpiresAt == nil || !sub.ExpiresAt.After(time.Now()) {
		return false
	}
	return true
}

func Slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" {
		return "guide"
	}
	return out
}

func ValidateMaxGuests(n int) error {
	if n < 1 {
		return domain.ErrInvalidMaxGuests
	}
	if n > domain.MaxGuestsCap {
		return domain.ErrInvalidMaxGuests
	}
	return nil
}
