package changetransactiontariff

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a ChangeTransactionTariffRequest message
// (section 1.9.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// TransactionId is transactionId, identifierString[0..36], 1..1. Spec:
	// "Required. Transaction id for new tariff."
	TransactionId types.IdentifierString36
	// Tariff is tariff, [types.TariffType], 1..1. Spec: "Required. New tariff
	// to use for transaction."
	Tariff types.TariffType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ChangeTransactionTariffRequest message.
//
// Fields: transactionId (identifierString[0..36], 1..1), tariff
// ([types.TariffType], 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.9.1
// ChangeTransactionTariffRequest.
type Request struct {
	transactionId types.IdentifierString36
	tariff        types.TariffType
	customData    *types.CustomDataType
}

// NewRequest returns the ChangeTransactionTariffRequest message with the given
// fields. Section 1.9.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		transactionId: fields.TransactionId,
		tariff:        fields.Tariff,
		customData:    clone.Pointer(fields.CustomData),
	}
}

// TransactionId returns transactionId (section 1.9.1): "Transaction id for new
// tariff."
func (r Request) TransactionId() types.IdentifierString36 {
	return r.transactionId
}

// Tariff returns tariff (section 1.9.1): "New tariff to use for transaction."
func (r Request) Tariff() types.TariffType {
	return r.tariff
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
