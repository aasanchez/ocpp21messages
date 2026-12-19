package getchargingprofiles

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// GetChargingProfilesResponse.
	responseSection = "Messages 1.27.2"
	// responseStatusRule is the description of status in section 1.27.2.
	responseStatusRule = "Required. This indicates whether the Charging " +
		"Station is able to process this request and will send " +
		"ReportChargingProfilesRequest messages."
)

// ResponseFields holds the fields of a GetChargingProfilesResponse message
// (section 1.27.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.GetChargingProfileStatusEnumType], 1..1. Spec:
	// "Required. This indicates whether the Charging Station is able to process
	// this request and will send ReportChargingProfilesRequest messages."
	Status types.GetChargingProfileStatusEnumType
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetChargingProfilesResponse message. Spec: "This
// contains the field definition of the GetChargingProfilesResponse PDU sent by
// the Charging Station to the CSMS in response to a
// GetChargingProfilesRequest."
//
// Fields: status ([types.GetChargingProfileStatusEnumType], 1..1), statusInfo
// ([types.StatusInfoType], 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.27.2
// GetChargingProfilesResponse.
type Response struct {
	status     types.GetChargingProfileStatusEnumType
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewResponse returns the GetChargingProfilesResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of
//     [types.GetChargingProfileStatusEnumType] (section 3.46). The empty
//     string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"GetChargingProfileStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.46",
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

// Status returns status (section 1.27.2): "This indicates whether the Charging
// Station is able to process this request and will send
// ReportChargingProfilesRequest messages."
func (r Response) Status() types.GetChargingProfileStatusEnumType {
	return r.status
}

// StatusInfo returns a copy of statusInfo (section 1.27.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
