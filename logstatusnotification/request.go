package logstatusnotification

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// LogStatusNotificationRequest.
	requestSection = "Messages 1.42.1"
	// requestStatusRule is the description of status in section 1.42.1.
	requestStatusRule = "Required. This contains the status of the log " +
		"upload."
)

// RequestFields holds the fields of a LogStatusNotificationRequest message
// (section 1.42.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Status is status, [types.UploadLogStatusEnumType], 1..1. Spec: "Required.
	// This contains the status of the log upload."
	Status types.UploadLogStatusEnumType
	// RequestId is requestId, integer, 0..1. Spec: "Optional. The request id
	// that was provided in GetLogRequest that started this log upload. This
	// field is mandatory, unless the message was triggered by a
	// TriggerMessageRequest AND there is no log upload ongoing."
	RequestId *types.Integer
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// (2.1) Detailed status info"
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 LogStatusNotificationRequest message. Spec: "This
// contains the field definition of the LogStatusNotificationRequest PDU sent by
// the Charging Station to the CSMS."
//
// Fields: status ([types.UploadLogStatusEnumType], 1..1), requestId (integer,
// 0..1), statusInfo ([types.StatusInfoType], 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.42.1
// LogStatusNotificationRequest.
type Request struct {
	status     types.UploadLogStatusEnumType
	requestId  *types.Integer
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewRequest returns the LogStatusNotificationRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.UploadLogStatusEnumType]
//     (section 3.109). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"UploadLogStatusEnumType",
			fields.Status,
			requestStatusRule,
			requestSection,
			"Enumerations 3.109",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		status:     fields.Status,
		requestId:  clone.Pointer(fields.RequestId),
		statusInfo: clone.Pointer(fields.StatusInfo),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.42.1): "This contains the status of the log
// upload."
func (r Request) Status() types.UploadLogStatusEnumType {
	return r.status
}

// RequestId returns a copy of requestId (section 1.42.1), or nil if the field
// is absent: "The request id that was provided in GetLogRequest that started
// this log upload. This field is mandatory, unless the message was triggered by
// a TriggerMessageRequest AND there is no log upload ongoing."
func (r Request) RequestId() *types.Integer {
	return clone.Pointer(r.requestId)
}

// StatusInfo returns a copy of statusInfo (section 1.42.1), or nil if the field
// is absent: "(2.1) Detailed status info"
func (r Request) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
