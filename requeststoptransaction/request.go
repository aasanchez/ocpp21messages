package requeststoptransaction

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a RequestStopTransactionRequest message
// (section 1.67.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// TransactionId is transactionId, identifierString[0..36], 1..1. Spec:
	// "Required. The identifier of the transaction which the Charging Station
	// is requested to stop."
	TransactionId types.IdentifierString36
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 RequestStopTransactionRequest message. Spec: "This
// contains the field definitions of the RequestStopTransactionRequest PDU sent
// to Charging Station by CSMS."
//
// Fields: transactionId (identifierString[0..36], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.67.1
// RequestStopTransactionRequest.
type Request struct {
	transactionId types.IdentifierString36
	customData    *types.CustomDataType
}

// NewRequest returns the RequestStopTransactionRequest message with the given
// fields. Section 1.67.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		transactionId: fields.TransactionId,
		customData:    clone.Pointer(fields.CustomData),
	}
}

// TransactionId returns transactionId (section 1.67.1): "The identifier of the
// transaction which the Charging Station is requested to stop."
func (r Request) TransactionId() types.IdentifierString36 {
	return r.transactionId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
