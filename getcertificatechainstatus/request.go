package getcertificatechainstatus

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// GetCertificateChainStatusRequest.
	requestSection = "Messages 1.25.1"
	// requestCertificateStatusRequestsMinItems is the least number of items of
	// certificateStatusRequests (1..4).
	requestCertificateStatusRequestsMinItems = 1
	// requestCertificateStatusRequestsMaxItems is the largest number of items
	// of certificateStatusRequests (1..4); 0 means no maximum.
	requestCertificateStatusRequestsMaxItems = 4
	// requestCertificateStatusRequestsRule is the description of
	// certificateStatusRequests in section 1.25.1.
	requestCertificateStatusRequestsRule = "Required. Certificate to check " +
		"revocation status for."
)

// RequestFields holds the fields of a GetCertificateChainStatusRequest message
// (section 1.25.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// CertificateStatusRequests is certificateStatusRequests,
	// [types.CertificateStatusRequestInfoType], 1..4. Spec: "Required.
	// Certificate to check revocation status for."
	CertificateStatusRequests []types.CertificateStatusRequestInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetCertificateChainStatusRequest message.
//
// Fields: certificateStatusRequests ([types.CertificateStatusRequestInfoType],
// 1..4), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.25.1
// GetCertificateChainStatusRequest.
type Request struct {
	certificateStatusRequests []types.CertificateStatusRequestInfoType
	customData                *types.CustomDataType
}

// NewRequest returns the GetCertificateChainStatusRequest message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Request. Each Field is the path of the field in the message. The rules:
//   - certificateStatusRequests: 1 to 4 items (1..4).
//   - certificateStatusRequests: a value built by
//     [types.NewCertificateStatusRequestInfoType], not the zero value
//     CertificateStatusRequestInfoType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"certificateStatusRequests",
			"CertificateStatusRequestInfoType",
			requestCertificateStatusRequestsRule,
			requestSection,
			len(fields.CertificateStatusRequests),
			requestCertificateStatusRequestsMinItems,
			requestCertificateStatusRequestsMaxItems,
		),
		check.ClassItems(
			"certificateStatusRequests",
			fields.CertificateStatusRequests,
			types.NewCertificateStatusRequestInfoType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		certificateStatusRequests: clone.Slice(
			fields.CertificateStatusRequests,
		),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// CertificateStatusRequests returns a copy of certificateStatusRequests
// (section 1.25.1): "Certificate to check revocation status for." It copies the
// list on each call: call it once and keep the result.
func (r Request) CertificateStatusRequests() []types.CertificateStatusRequestInfoType {
	return clone.Slice(r.certificateStatusRequests)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
