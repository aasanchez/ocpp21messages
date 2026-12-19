package publishfirmwarestatusnotification

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// PublishFirmwareStatusNotificationRequest.
	requestSection = "Messages 1.61.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestRequestIdMin is the smallest value of requestId (integer, 0 <=
	// val).
	requestRequestIdMin = 0
	// requestStatusRule is the description of status in section 1.61.1.
	requestStatusRule = "Required. This contains the progress status of the " +
		"publishfirmware installation."
)

// RequestFields holds the fields of a PublishFirmwareStatusNotificationRequest
// message (section 1.61.1). Build each field with its constructor in
// ocpp21types. Set an optional field to nil to leave it absent.
type RequestFields struct {
	// Status is status, [types.PublishFirmwareStatusEnumType], 1..1. Spec:
	// "Required. This contains the progress status of the publishfirmware
	// installation."
	Status types.PublishFirmwareStatusEnumType
	// Location is location, string[0..2000], 0..*. Spec: "Optional. Required if
	// status is Published. Can be multiple URI’s, if the Local Controller
	// supports e.g. HTTP, HTTPS, and FTP."
	Location []types.String2000
	// RequestId is requestId, integer, 0 <= val, 0..1. Spec: "Optional. The
	// request id that was provided in the PublishFirmwareRequest which
	// triggered this action."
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

// Request is the OCPP 2.1 PublishFirmwareStatusNotificationRequest message.
// Spec: "This contains the field definition of the
// PublishFirmwareStatusNotificationRequest PDU sent by the Charging Station to
// the CSMS."
//
// Fields: status ([types.PublishFirmwareStatusEnumType], 1..1), location
// (string[0..2000], 0..*), requestId (integer, 0 <= val, 0..1), statusInfo
// ([types.StatusInfoType], 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.61.1
// PublishFirmwareStatusNotificationRequest.
type Request struct {
	status     types.PublishFirmwareStatusEnumType
	location   []types.String2000
	requestId  *types.Integer
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewRequest returns the PublishFirmwareStatusNotificationRequest message with
// the given fields. It returns an error that joins one [*types.ValidationError]
// for each rule that fails (see [types.ValidationErrors]), and then the zero
// Request. Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.PublishFirmwareStatusEnumType]
//     (section 3.81). The empty string wraps [types.ErrEmptyValue].
//   - requestId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"PublishFirmwareStatusEnumType",
			fields.Status,
			requestStatusRule,
			requestSection,
			"Enumerations 3.81",
		),
		check.OptionalInteger(
			"requestId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.RequestId,
			requestRequestIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		status:     fields.Status,
		location:   clone.Slice(fields.Location),
		requestId:  clone.Pointer(fields.RequestId),
		statusInfo: clone.Pointer(fields.StatusInfo),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.61.1): "This contains the progress status of
// the publishfirmware installation."
func (r Request) Status() types.PublishFirmwareStatusEnumType {
	return r.status
}

// Location returns a copy of location (section 1.61.1): "Required if status is
// Published. Can be multiple URI’s, if the Local Controller supports e.g. HTTP,
// HTTPS, and FTP." It copies the list on each call: call it once and keep the
// result.
func (r Request) Location() []types.String2000 {
	return clone.Slice(r.location)
}

// RequestId returns a copy of requestId (section 1.61.1), or nil if the field
// is absent: "The request id that was provided in the PublishFirmwareRequest
// which triggered this action."
func (r Request) RequestId() *types.Integer {
	return clone.Pointer(r.requestId)
}

// StatusInfo returns a copy of statusInfo (section 1.61.1), or nil if the field
// is absent: "(2.1) Detailed status info"
func (r Request) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
