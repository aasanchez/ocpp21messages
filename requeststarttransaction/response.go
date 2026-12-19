package requeststarttransaction

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// RequestStartTransactionResponse.
	responseSection = "Messages 1.66.2"
	// responseStatusRule is the description of status in section 1.66.2.
	responseStatusRule = "Required. Status indicating whether the Charging " +
		"Station accepts the request to start a transaction."
)

// ResponseFields holds the fields of a RequestStartTransactionResponse message
// (section 1.66.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.RequestStartStopStatusEnumType], 1..1. Spec:
	// "Required. Status indicating whether the Charging Station accepts the
	// request to start a transaction."
	Status types.RequestStartStopStatusEnumType
	// TransactionId is transactionId, identifierString[0..36], 0..1. Spec:
	// "Optional. When the transaction was already started by the Charging
	// Station before the RequestStartTransactionRequest was received, for
	// example: cable plugged in first. This contains the transactionId of the
	// already started transaction."
	TransactionId *types.IdentifierString36
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 RequestStartTransactionResponse message. Spec: "This
// contains the field definitions of the RequestStartTransactionResponse PDU
// sent from Charging Station to CSMS."
//
// Fields: status ([types.RequestStartStopStatusEnumType], 1..1), transactionId
// (identifierString[0..36], 0..1), statusInfo ([types.StatusInfoType], 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.66.2
// RequestStartTransactionResponse.
type Response struct {
	status        types.RequestStartStopStatusEnumType
	transactionId *types.IdentifierString36
	statusInfo    *types.StatusInfoType
	customData    *types.CustomDataType
}

// NewResponse returns the RequestStartTransactionResponse message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Response. Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.RequestStartStopStatusEnumType]
//     (section 3.87). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"RequestStartStopStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.87",
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:        fields.Status,
		transactionId: clone.Pointer(fields.TransactionId),
		statusInfo:    clone.Pointer(fields.StatusInfo),
		customData:    clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.66.2): "Status indicating whether the
// Charging Station accepts the request to start a transaction."
func (r Response) Status() types.RequestStartStopStatusEnumType {
	return r.status
}

// TransactionId returns a copy of transactionId (section 1.66.2), or nil if the
// field is absent: "When the transaction was already started by the Charging
// Station before the RequestStartTransactionRequest was received, for example:
// cable plugged in first. This contains the transactionId of the already
// started transaction."
func (r Response) TransactionId() *types.IdentifierString36 {
	return clone.Pointer(r.transactionId)
}

// StatusInfo returns a copy of statusInfo (section 1.66.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
