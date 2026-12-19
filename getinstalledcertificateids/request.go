package getinstalledcertificateids

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a GetInstalledCertificateIdsRequest message
// (section 1.31.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// CertificateType is certificateType, [types.GetCertificateIdUseEnumType],
	// 0..*. Spec: "Optional. Indicates the type of certificates requested. When
	// omitted, all certificate types are requested."
	CertificateType []types.GetCertificateIdUseEnumType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetInstalledCertificateIdsRequest message. Spec:
// "Used by the CSMS to request an overview of the installed certificates on a
// Charging Station."
//
// Fields: certificateType ([types.GetCertificateIdUseEnumType], 0..*),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.31.1
// GetInstalledCertificateIdsRequest.
type Request struct {
	certificateType []types.GetCertificateIdUseEnumType
	customData      *types.CustomDataType
}

// NewRequest returns the GetInstalledCertificateIdsRequest message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Request. Each Field is the path of the field in the message. The rules:
//   - certificateType: each item a value of
//     [types.GetCertificateIdUseEnumType] (section 3.44).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.EnumItems(
			"certificateType",
			"GetCertificateIdUseEnumType",
			fields.CertificateType,
			"Enumerations 3.44",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		certificateType: clone.Slice(fields.CertificateType),
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// CertificateType returns a copy of certificateType (section 1.31.1):
// "Indicates the type of certificates requested. When omitted, all certificate
// types are requested." It copies the list on each call: call it once and keep
// the result.
func (r Request) CertificateType() []types.GetCertificateIdUseEnumType {
	return clone.Slice(r.certificateType)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
