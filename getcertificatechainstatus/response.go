package getcertificatechainstatus

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// GetCertificateChainStatusResponse.
	responseSection = "Messages 1.25.2"
	// responseCertificateStatusMinItems is the least number of items of
	// certificateStatus (1..4).
	responseCertificateStatusMinItems = 1
	// responseCertificateStatusMaxItems is the largest number of items of
	// certificateStatus (1..4); 0 means no maximum.
	responseCertificateStatusMaxItems = 4
	// responseCertificateStatusRule is the description of certificateStatus in
	// section 1.25.2.
	responseCertificateStatusRule = "Required. Status of the certificate " +
		"revocation check."
)

// ResponseFields holds the fields of a GetCertificateChainStatusResponse
// message (section 1.25.2). Build each field with its constructor in
// ocpp21types. Set an optional field to nil to leave it absent.
type ResponseFields struct {
	// CertificateStatus is certificateStatus, [types.CertificateStatusType],
	// 1..4. Spec: "Required. Status of the certificate revocation check."
	CertificateStatus []types.CertificateStatusType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetCertificateChainStatusResponse message.
//
// Fields: certificateStatus ([types.CertificateStatusType], 1..4), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.25.2
// GetCertificateChainStatusResponse.
type Response struct {
	certificateStatus []types.CertificateStatusType
	customData        *types.CustomDataType
}

// NewResponse returns the GetCertificateChainStatusResponse message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Response. Each Field is the path of the field in the message. The rules:
//   - certificateStatus: 1 to 4 items (1..4).
//   - certificateStatus: a value built by [types.NewCertificateStatusType],
//     not the zero value CertificateStatusType{}, which breaks the rules of
//     its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.Items(
			"certificateStatus",
			"CertificateStatusType",
			responseCertificateStatusRule,
			responseSection,
			len(fields.CertificateStatus),
			responseCertificateStatusMinItems,
			responseCertificateStatusMaxItems,
		),
		check.ClassItems(
			"certificateStatus",
			fields.CertificateStatus,
			types.NewCertificateStatusType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		certificateStatus: clone.Slice(fields.CertificateStatus),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// CertificateStatus returns a copy of certificateStatus (section 1.25.2):
// "Status of the certificate revocation check." It copies the list on each
// call: call it once and keep the result.
func (r Response) CertificateStatus() []types.CertificateStatusType {
	return clone.Slice(r.certificateStatus)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
