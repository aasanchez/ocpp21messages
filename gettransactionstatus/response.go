package gettransactionstatus

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// ResponseFields holds the fields of a GetTransactionStatusResponse message
// (section 1.38.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// OngoingIndicator is ongoingIndicator, boolean, 0..1. Spec: "Optional.
	// Whether the transaction is still ongoing."
	OngoingIndicator *bool
	// MessagesInQueue is messagesInQueue, boolean, 1..1. Spec: "Required.
	// Whether there are still message to be delivered."
	MessagesInQueue bool
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetTransactionStatusResponse message. Spec: "The
// response to a GetTransactionStatusRequest, sent by the Charging Station to
// the CSMS."
//
// Fields: ongoingIndicator (boolean, 0..1), messagesInQueue (boolean, 1..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.38.2
// GetTransactionStatusResponse.
type Response struct {
	ongoingIndicator *bool
	messagesInQueue  bool
	customData       *types.CustomDataType
}

// NewResponse returns the GetTransactionStatusResponse message with the given
// fields. Section 1.38.2 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewResponse cannot fail and
// returns no error.
func NewResponse(fields ResponseFields) Response {
	return Response{
		ongoingIndicator: clone.Pointer(fields.OngoingIndicator),
		messagesInQueue:  fields.MessagesInQueue,
		customData:       clone.Pointer(fields.CustomData),
	}
}

// OngoingIndicator returns a copy of ongoingIndicator (section 1.38.2), or nil
// if the field is absent: "Whether the transaction is still ongoing."
func (r Response) OngoingIndicator() *bool {
	return clone.Pointer(r.ongoingIndicator)
}

// MessagesInQueue returns messagesInQueue (section 1.38.2): "Whether there are
// still message to be delivered."
func (r Response) MessagesInQueue() bool {
	return r.messagesInQueue
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
