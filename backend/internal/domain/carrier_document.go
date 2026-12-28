package domain

import (
	"slices"
	"time"
)

const (
	CarrierDocPassport            = "passport"
	CarrierDocVehicleRegistration = "vehicle_registration"
	CarrierDocFOPRegistration     = "fop_registration"
	CarrierDocCompanyRegistration = "company_registration"
	CarrierDocTransportLicense    = "transport_license"
)

var carrierDocumentTypes = []string{
	CarrierDocPassport, CarrierDocVehicleRegistration, CarrierDocFOPRegistration,
	CarrierDocCompanyRegistration, CarrierDocTransportLicense,
}

// CarrierDocument — завантажений документ. StorageKey назовні не віддається.
type CarrierDocument struct {
	ID         int64     `json:"id"`
	ProviderID int64     `json:"-"`
	Type       string    `json:"type"`
	StorageKey string    `json:"-"`
	MimeType   string    `json:"mime_type"`
	SizeBytes  int64     `json:"size_bytes"`
	UploadedAt time.Time `json:"uploaded_at"`
}

func ValidCarrierDocumentType(t string) bool { return slices.Contains(carrierDocumentTypes, t) }

// RequiredCarrierDocuments — комплект для значка «Перевірений перевізник» за статусом перевізника.
func RequiredCarrierDocuments(carrierType string) []string {
	switch carrierType {
	case CarrierTypeCompany:
		return []string{CarrierDocCompanyRegistration, CarrierDocTransportLicense}
	case CarrierTypeFOP:
		return []string{CarrierDocFOPRegistration}
	default:
		return []string{CarrierDocPassport, CarrierDocVehicleRegistration}
	}
}
