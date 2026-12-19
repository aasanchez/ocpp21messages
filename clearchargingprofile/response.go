package clearchargingprofile

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// ClearChargingProfileResponse.
	responseSection = "Messages 1.11.2"
	// responseStatusRule is the description of status in section 1.11.2.
	responseStatusRule = "Required. Indicates if the Charging Station was " +
		"able to execute the request."
)

// ResponseFields holds the fields of a ClearChargingProfileResponse message
// (section 1.11.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.ClearChargingProfileStatusEnumType], 1..1. Spec:
	// "Required. Indicates if the Charging Station was able to execute the
	// request."
	Status types.ClearChargingProfileStatusEnumType
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 ClearChargingProfileResponse message. Spec: "This
// contains the field definition of the ClearChargingProfileResponse PDU sent by
// the Charging Station to the CSMS in response to a
// ClearChargingProfileRequest."
//
// Fields: status ([types.ClearChargingProfileStatusEnumType], 1..1), statusInfo
// ([types.StatusInfoType], 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.11.2
// ClearChargingProfileResponse.
type Response struct {
	status     types.ClearChargingProfileStatusEnumType
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewResponse returns the ClearChargingProfileResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of
//     [types.ClearChargingProfileStatusEnumType] (section 3.20). The empty
//     string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"ClearChargingProfileStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.20",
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

// Status returns status (section 1.11.2): "Indicates if the Charging Station
// was able to execute the request."
func (r Response) Status() types.ClearChargingProfileStatusEnumType {
	return r.status
}

// StatusInfo returns a copy of statusInfo (section 1.11.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
