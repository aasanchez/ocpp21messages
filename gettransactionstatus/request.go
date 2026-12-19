package gettransactionstatus

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a GetTransactionStatusRequest message
// (section 1.38.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// TransactionId is transactionId, identifierString[0..36], 0..1. Spec:
	// "Optional. The Id of the transaction for which the status is requested."
	TransactionId *types.IdentifierString36
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetTransactionStatusRequest message. Spec: "With this
// message, the CSMS can ask the Charging Station whether it has
// transaction-related messages waiting to be delivered to the CSMS. When a
// transactionId is provided, only messages for a specific transaction are asked
// for."
//
// Fields: transactionId (identifierString[0..36], 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.38.1
// GetTransactionStatusRequest.
type Request struct {
	transactionId *types.IdentifierString36
	customData    *types.CustomDataType
}

// NewRequest returns the GetTransactionStatusRequest message with the given
// fields. Section 1.38.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		transactionId: clone.Pointer(fields.TransactionId),
		customData:    clone.Pointer(fields.CustomData),
	}
}

// TransactionId returns a copy of transactionId (section 1.38.1), or nil if the
// field is absent: "The Id of the transaction for which the status is
// requested."
func (r Request) TransactionId() *types.IdentifierString36 {
	return clone.Pointer(r.transactionId)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
