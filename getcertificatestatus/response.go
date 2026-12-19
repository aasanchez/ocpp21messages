package getcertificatestatus

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// GetCertificateStatusResponse.
	responseSection = "Messages 1.26.2"
	// responseStatusRule is the description of status in section 1.26.2.
	responseStatusRule = "Required. This indicates whether the charging " +
		"station was able to retrieve the OCSP certificate status."
	// responseOcspResultRule is the rule of ocspResult in section 1.26.2.
	responseOcspResultRule = "MAY only be omitted when status is not " +
		"Accepted."
)

// ResponseFields holds the fields of a GetCertificateStatusResponse message
// (section 1.26.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.GetCertificateStatusEnumType], 1..1. Spec:
	// "Required. This indicates whether the charging station was able to
	// retrieve the OCSP certificate status."
	Status types.GetCertificateStatusEnumType
	// OcspResult is ocspResult, string[0..18000], 0..1. Spec: "Optional. (2.1)
	// OCSPResponse class as defined in IETF RFC 6960. DER encoded (as defined
	// in IETF RFC 6960), and then base64 encoded. MAY only be omitted when
	// status is not Accepted. The minimum supported length is 18000. If a
	// longer ocspResult is supported, then the supported length must be
	// communicated in variable OCPPCommCtrlr.FieldLength[
	// 'GetCertificateStatusResponse.ocspResult' ]."
	OcspResult *types.String18000
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetCertificateStatusResponse message. Spec: "This
// contains the field definition of the GetCertificateStatusResponse PDU sent by
// the CSMS to the Charging Station."
//
// Fields: status ([types.GetCertificateStatusEnumType], 1..1), ocspResult
// (string[0..18000], 0..1), statusInfo ([types.StatusInfoType], 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.26.2
// GetCertificateStatusResponse.
type Response struct {
	status     types.GetCertificateStatusEnumType
	ocspResult *types.String18000
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewResponse returns the GetCertificateStatusResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.GetCertificateStatusEnumType]
//     (section 3.45). The empty string wraps [types.ErrEmptyValue].
//   - ocspResult: "MAY only be omitted when status is not Accepted." When
//     status is Accepted and ocspResult is nil, the error wraps
//     [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"GetCertificateStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.45",
		),
		checkOcspResult(fields),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:     fields.Status,
		ocspResult: clone.Pointer(fields.OcspResult),
		statusInfo: clone.Pointer(fields.StatusInfo),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.26.2): "This indicates whether the charging
// station was able to retrieve the OCSP certificate status."
func (r Response) Status() types.GetCertificateStatusEnumType {
	return r.status
}

// OcspResult returns a copy of ocspResult (section 1.26.2), or nil if the field
// is absent: "(2.1) OCSPResponse class as defined in IETF RFC 6960. DER encoded
// (as defined in IETF RFC 6960), and then base64 encoded. MAY only be omitted
// when status is not Accepted. The minimum supported length is 18000. If a
// longer ocspResult is supported, then the supported length must be
// communicated in variable OCPPCommCtrlr.FieldLength[
// 'GetCertificateStatusResponse.ocspResult' ]."
func (r Response) OcspResult() *types.String18000 {
	return clone.Pointer(r.ocspResult)
}

// StatusInfo returns a copy of statusInfo (section 1.26.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}

// checkOcspResult returns a [*types.ValidationError] when status is Accepted
// and ocspResult is absent (section 1.26.2).
func checkOcspResult(fields ResponseFields) error {
	if fields.Status != types.GetCertificateStatusEnumTypeAccepted ||
		fields.OcspResult != nil {
		return nil
	}

	return check.Empty(
		"ocspResult",
		"string[0..18000]",
		responseOcspResultRule,
		responseSection,
	)
}
