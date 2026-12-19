package getcompositeschedule

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// GetCompositeScheduleResponse.
	responseSection = "Messages 1.28.2"
	// responseStatusRule is the description of status in section 1.28.2.
	responseStatusRule = "Required. The Charging Station will indicate if it " +
		"was able to process the request"
	// responseScheduleRule is the rule of schedule in section 1.28.2.
	responseScheduleRule = "It may only be omitted when this message " +
		"contains status Rejected."
)

// ResponseFields holds the fields of a GetCompositeScheduleResponse message
// (section 1.28.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required.
	// The Charging Station will indicate if it was able to process the request"
	Status types.GenericStatusEnumType
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// Schedule is schedule, [types.CompositeScheduleType], 0..1. Spec:
	// "Optional. This field contains the calculated composite schedule. It may
	// only be omitted when this message contains status Rejected."
	Schedule *types.CompositeScheduleType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetCompositeScheduleResponse message. Spec: "This
// contains the field definition of the GetCompositeScheduleResponse PDU sent by
// the Charging Station to the CSMS in response to a GetCompositeScheduleRequest
// ."
//
// Fields: status ([types.GenericStatusEnumType], 1..1), statusInfo
// ([types.StatusInfoType], 0..1), schedule ([types.CompositeScheduleType],
// 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.28.2
// GetCompositeScheduleResponse.
type Response struct {
	status     types.GenericStatusEnumType
	statusInfo *types.StatusInfoType
	schedule   *types.CompositeScheduleType
	customData *types.CustomDataType
}

// NewResponse returns the GetCompositeScheduleResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.GenericStatusEnumType] (section
//     3.43). The empty string wraps [types.ErrEmptyValue].
//   - schedule: a value built by [types.NewCompositeScheduleType], not the
//     zero value CompositeScheduleType{}, which breaks the rules of its type.
//   - schedule: "It may only be omitted when this message contains status
//     Rejected." When status is Accepted and schedule is nil, the error wraps
//     [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"GenericStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.43",
		),
		check.OptionalClass(
			"schedule",
			fields.Schedule,
			types.NewCompositeScheduleType,
		),
		checkSchedule(fields),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:     fields.Status,
		statusInfo: clone.Pointer(fields.StatusInfo),
		schedule:   clone.Pointer(fields.Schedule),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.28.2): "The Charging Station will indicate
// if it was able to process the request"
func (r Response) Status() types.GenericStatusEnumType {
	return r.status
}

// StatusInfo returns a copy of statusInfo (section 1.28.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// Schedule returns a copy of schedule (section 1.28.2), or nil if the field is
// absent: "This field contains the calculated composite schedule. It may only
// be omitted when this message contains status Rejected."
func (r Response) Schedule() *types.CompositeScheduleType {
	return clone.Pointer(r.schedule)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}

// checkSchedule returns a [*types.ValidationError] when status is Accepted
// and schedule is absent (section 1.28.2).
func checkSchedule(fields ResponseFields) error {
	if fields.Status != types.GenericStatusEnumTypeAccepted ||
		fields.Schedule != nil {
		return nil
	}

	return check.Empty(
		"schedule",
		"CompositeScheduleType",
		responseScheduleRule,
		responseSection,
	)
}
