package vatnumbervalidation

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// VatNumberValidationResponse.
	responseSection = "Messages 1.91.2"
	// responseNonNegativeType is an integer field type as the spec writes it.
	responseNonNegativeType = "integer, 0 <= val"
	// responseNonNegativeRule is the range of a responseNonNegativeType field.
	responseNonNegativeRule = "0 <= val"
	// responseEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	responseEvseIdMin = 0
	// responseStatusRule is the description of status in section 1.91.2.
	responseStatusRule = "Required. Result of operation."
)

// ResponseFields holds the fields of a VatNumberValidationResponse message
// (section 1.91.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// VatNumber is vatNumber, string[0..20], 1..1. Spec: "Required. VAT number
	// that was requested."
	VatNumber types.String20
	// EvseId is evseId, integer, 0 <= val, 0..1. Spec: "Optional. EVSE id for
	// which check was requested."
	EvseId *types.Integer
	// Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required.
	// Result of operation."
	Status types.GenericStatusEnumType
	// Company is company, [types.AddressType], 0..1. Spec: "Optional. Company
	// address associated with vatNumber."
	Company *types.AddressType
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Additional info on status"
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 VatNumberValidationResponse message.
//
// Fields: vatNumber (string[0..20], 1..1), evseId (integer, 0 <= val, 0..1),
// status ([types.GenericStatusEnumType], 1..1), company ([types.AddressType],
// 0..1), statusInfo ([types.StatusInfoType], 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.91.2
// VatNumberValidationResponse.
type Response struct {
	vatNumber  types.String20
	evseId     *types.Integer
	status     types.GenericStatusEnumType
	company    *types.AddressType
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewResponse returns the VatNumberValidationResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 0 <= val.
//   - status: required, and a value of [types.GenericStatusEnumType] (section
//     3.43). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.OptionalInteger(
			"evseId",
			responseNonNegativeType,
			responseNonNegativeRule,
			responseSection,
			fields.EvseId,
			responseEvseIdMin,
			math.MaxInt32,
		),
		check.RequiredEnum(
			"status",
			"GenericStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.43",
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		vatNumber:  fields.VatNumber,
		evseId:     clone.Pointer(fields.EvseId),
		status:     fields.Status,
		company:    clone.Pointer(fields.Company),
		statusInfo: clone.Pointer(fields.StatusInfo),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// VatNumber returns vatNumber (section 1.91.2): "VAT number that was
// requested."
func (r Response) VatNumber() types.String20 {
	return r.vatNumber
}

// EvseId returns a copy of evseId (section 1.91.2), or nil if the field is
// absent: "EVSE id for which check was requested."
func (r Response) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// Status returns status (section 1.91.2): "Result of operation."
func (r Response) Status() types.GenericStatusEnumType {
	return r.status
}

// Company returns a copy of company (section 1.91.2), or nil if the field is
// absent: "Company address associated with vatNumber."
func (r Response) Company() *types.AddressType {
	return clone.Pointer(r.company)
}

// StatusInfo returns a copy of statusInfo (section 1.91.2), or nil if the field
// is absent: "Additional info on status"
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
