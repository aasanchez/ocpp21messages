package notifyprioritycharging

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a NotifyPriorityChargingRequest message
// (section 1.55.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// TransactionId is transactionId, identifierString[0..36], 1..1. Spec:
	// "Required. The transaction for which priority charging is requested."
	TransactionId types.IdentifierString36
	// Activated is activated, boolean, 1..1. Spec: "Required. True if priority
	// charging was activated. False if it has stopped using the priority
	// charging profile."
	Activated bool
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyPriorityChargingRequest message. Spec: "(2.1)
// Message sent by Charging Station to notify CSMS that it has switched to the
// priority charging profile, that allows for the maximum possible current or
// power under current circumstances. Message contains a transactionId, because
// it only applies to the transaction in progress."
//
// Fields: transactionId (identifierString[0..36], 1..1), activated (boolean,
// 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.55.1
// NotifyPriorityChargingRequest.
type Request struct {
	transactionId types.IdentifierString36
	activated     bool
	customData    *types.CustomDataType
}

// NewRequest returns the NotifyPriorityChargingRequest message with the given
// fields. Section 1.55.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		transactionId: fields.TransactionId,
		activated:     fields.Activated,
		customData:    clone.Pointer(fields.CustomData),
	}
}

// TransactionId returns transactionId (section 1.55.1): "The transaction for
// which priority charging is requested."
func (r Request) TransactionId() types.IdentifierString36 {
	return r.transactionId
}

// Activated returns activated (section 1.55.1): "True if priority charging was
// activated. False if it has stopped using the priority charging profile."
func (r Request) Activated() bool {
	return r.activated
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
