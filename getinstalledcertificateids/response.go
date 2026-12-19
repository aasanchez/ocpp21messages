package getinstalledcertificateids

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// GetInstalledCertificateIdsResponse.
	responseSection = "Messages 1.31.2"
	// responseStatusRule is the description of status in section 1.31.2.
	responseStatusRule = "Required. Charging Station indicates if it can " +
		"process the request."
)

// ResponseFields holds the fields of a GetInstalledCertificateIdsResponse
// message (section 1.31.2). Build each field with its constructor in
// ocpp21types. Set an optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.GetInstalledCertificateStatusEnumType], 1..1.
	// Spec: "Required. Charging Station indicates if it can process the
	// request."
	Status types.GetInstalledCertificateStatusEnumType
	// CertificateHashDataChain is certificateHashDataChain,
	// [types.CertificateHashDataChainType], 0..*. Spec: "Optional. The Charging
	// Station includes the Certificate information for each available
	// certificate."
	CertificateHashDataChain []types.CertificateHashDataChainType
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetInstalledCertificateIdsResponse message. Spec:
// "Response to a GetInstalledCertificateIDsRequest."
//
// Fields: status ([types.GetInstalledCertificateStatusEnumType], 1..1),
// certificateHashDataChain ([types.CertificateHashDataChainType], 0..*),
// statusInfo ([types.StatusInfoType], 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.31.2
// GetInstalledCertificateIdsResponse.
type Response struct {
	status                   types.GetInstalledCertificateStatusEnumType
	certificateHashDataChain []types.CertificateHashDataChainType
	statusInfo               *types.StatusInfoType
	customData               *types.CustomDataType
}

// NewResponse returns the GetInstalledCertificateIdsResponse message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Response. Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of
//     [types.GetInstalledCertificateStatusEnumType] (section 3.48). The empty
//     string wraps [types.ErrEmptyValue].
//   - certificateHashDataChain: a value built by
//     [types.NewCertificateHashDataChainType], not the zero value
//     CertificateHashDataChainType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"GetInstalledCertificateStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.48",
		),
		check.ClassItems(
			"certificateHashDataChain",
			fields.CertificateHashDataChain,
			types.NewCertificateHashDataChainType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:                   fields.Status,
		certificateHashDataChain: clone.Slice(fields.CertificateHashDataChain),
		statusInfo:               clone.Pointer(fields.StatusInfo),
		customData:               clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.31.2): "Charging Station indicates if it can
// process the request."
func (r Response) Status() types.GetInstalledCertificateStatusEnumType {
	return r.status
}

// CertificateHashDataChain returns a copy of certificateHashDataChain (section
// 1.31.2): "The Charging Station includes the Certificate information for each
// available certificate." It copies the list on each call: call it once and
// keep the result.
func (r Response) CertificateHashDataChain() []types.CertificateHashDataChainType {
	return clone.Slice(r.certificateHashDataChain)
}

// StatusInfo returns a copy of statusInfo (section 1.31.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
