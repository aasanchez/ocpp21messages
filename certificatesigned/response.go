package certificatesigned

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// CertificateSignedResponse.
	responseSection = "Messages 1.7.2"
	// responseStatusRule is the description of status in section 1.7.2.
	responseStatusRule = "Required. Returns whether certificate signing has " +
		"been accepted, otherwise rejected."
)

// ResponseFields holds the fields of a CertificateSignedResponse message
// (section 1.7.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.CertificateSignedStatusEnumType], 1..1. Spec:
	// "Required. Returns whether certificate signing has been accepted,
	// otherwise rejected."
	Status types.CertificateSignedStatusEnumType
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 CertificateSignedResponse message. Spec: "This
// contains the field definition of the CertificateSignedResponse PDU sent by
// the Charging Station to the CSMS in response to a CertificateSignedRequest."
//
// Fields: status ([types.CertificateSignedStatusEnumType], 1..1), statusInfo
// ([types.StatusInfoType], 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.7.2
// CertificateSignedResponse.
type Response struct {
	status     types.CertificateSignedStatusEnumType
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewResponse returns the CertificateSignedResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.CertificateSignedStatusEnumType]
//     (section 3.9). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"CertificateSignedStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.9",
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:     fields.Status,
		statusInfo: clone.Pointer(fields.StatusInfo),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.7.2): "Returns whether certificate signing
// has been accepted, otherwise rejected."
func (r Response) Status() types.CertificateSignedStatusEnumType {
	return r.status
}

// StatusInfo returns a copy of statusInfo (section 1.7.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
