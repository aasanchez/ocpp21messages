package bootnotification

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// BootNotificationResponse.
	responseSection = "Messages 1.5.2"
	// responseStatusRule is the description of status in section 1.5.2.
	responseStatusRule = "Required. This contains whether the Charging " +
		"Station has been registered within the CSMS."
)

// ResponseFields holds the fields of a BootNotificationResponse message
// (section 1.5.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// CurrentTime is currentTime, dateTime, 1..1. Spec: "Required. This
	// contains the CSMS’s current time."
	CurrentTime types.DateTime
	// Interval is interval, integer, 1..1. Spec: "Required. When Status is
	// Accepted, this contains the heartbeat interval in seconds. If the CSMS
	// returns something other than Accepted, the value of the interval field
	// indicates the minimum wait time before sending a next BootNotification
	// request."
	Interval types.Integer
	// Status is status, [types.RegistrationStatusEnumType], 1..1. Spec:
	// "Required. This contains whether the Charging Station has been registered
	// within the CSMS."
	Status types.RegistrationStatusEnumType
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 BootNotificationResponse message. Spec: "This
// contains the field definition of the BootNotificationResponse PDU sent by the
// CSMS to the Charging Station in response to a BootNotificationRequest."
//
// Fields: currentTime (dateTime, 1..1), interval (integer, 1..1), status
// ([types.RegistrationStatusEnumType], 1..1), statusInfo
// ([types.StatusInfoType], 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.5.2
// BootNotificationResponse.
type Response struct {
	currentTime types.DateTime
	interval    types.Integer
	status      types.RegistrationStatusEnumType
	statusInfo  *types.StatusInfoType
	customData  *types.CustomDataType
}

// NewResponse returns the BootNotificationResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.RegistrationStatusEnumType]
//     (section 3.85). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"RegistrationStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.85",
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		currentTime: fields.CurrentTime,
		interval:    fields.Interval,
		status:      fields.Status,
		statusInfo:  clone.Pointer(fields.StatusInfo),
		customData:  clone.Pointer(fields.CustomData),
	}, nil
}

// CurrentTime returns currentTime (section 1.5.2): "This contains the CSMS’s
// current time."
func (r Response) CurrentTime() types.DateTime {
	return r.currentTime
}

// Interval returns interval (section 1.5.2): "When Status is Accepted, this
// contains the heartbeat interval in seconds. If the CSMS returns something
// other than Accepted, the value of the interval field indicates the minimum
// wait time before sending a next BootNotification request."
func (r Response) Interval() types.Integer {
	return r.interval
}

// Status returns status (section 1.5.2): "This contains whether the Charging
// Station has been registered within the CSMS."
func (r Response) Status() types.RegistrationStatusEnumType {
	return r.status
}

// StatusInfo returns a copy of statusInfo (section 1.5.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
