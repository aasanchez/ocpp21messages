package datatransfer

import (
	"encoding/json"
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// DataTransferResponse.
	responseSection = "Messages 1.20.2"
	// responseStatusRule is the description of status in section 1.20.2.
	responseStatusRule = "Required. This indicates the success or failure of " +
		"the data transfer."
)

// ResponseFields holds the fields of a DataTransferResponse message (section
// 1.20.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.DataTransferStatusEnumType], 1..1. Spec:
	// "Required. This indicates the success or failure of the data transfer."
	Status types.DataTransferStatusEnumType
	// Data is data, anyType, 0..1. Spec: "Optional. Data without specified
	// length or format, in response to request." Any JSON value, as raw JSON
	// text. nil means that the field is absent. The package does not read it.
	Data json.RawMessage
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 DataTransferResponse message. Spec: "This contains
// the field definition of the DataTransferResponse PDU sent by the Charging
// Station to the CSMS or vice versa in response to a DataTransferRequest."
//
// Fields: status ([types.DataTransferStatusEnumType], 1..1), data (anyType,
// 0..1), statusInfo ([types.StatusInfoType], 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.20.2
// DataTransferResponse.
type Response struct {
	status     types.DataTransferStatusEnumType
	data       json.RawMessage
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewResponse returns the DataTransferResponse message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Response. Each
// Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.DataTransferStatusEnumType]
//     (section 3.30). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"DataTransferStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.30",
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:     fields.Status,
		data:       clone.Slice(fields.Data),
		statusInfo: clone.Pointer(fields.StatusInfo),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.20.2): "This indicates the success or
// failure of the data transfer."
func (r Response) Status() types.DataTransferStatusEnumType {
	return r.status
}

// Data returns a copy of data (section 1.20.2): "Data without specified length
// or format, in response to request." It returns nil if the field is absent.
func (r Response) Data() json.RawMessage {
	return clone.Slice(r.data)
}

// StatusInfo returns a copy of statusInfo (section 1.20.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
