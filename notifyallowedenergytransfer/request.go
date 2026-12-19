package notifyallowedenergytransfer

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyAllowedEnergyTransferRequest.
	requestSection = "Messages 1.44.1"
	// requestAllowedEnergyTransferMinItems is the least number of items of
	// allowedEnergyTransfer (1..*).
	requestAllowedEnergyTransferMinItems = 1
	// requestAllowedEnergyTransferMaxItems is the largest number of items of
	// allowedEnergyTransfer (1..*); 0 means no maximum.
	requestAllowedEnergyTransferMaxItems = 0
	// requestAllowedEnergyTransferRule is the description of
	// allowedEnergyTransfer in section 1.44.1.
	requestAllowedEnergyTransferRule = "Required. Modes of energy transfer " +
		"that are accepted by CSMS."
)

// RequestFields holds the fields of a NotifyAllowedEnergyTransferRequest
// message (section 1.44.1). Build each field with its constructor in
// ocpp21types. Set an optional field to nil to leave it absent.
type RequestFields struct {
	// TransactionId is transactionId, identifierString[0..36], 1..1. Spec:
	// "Required. The transaction for which the allowed energy transfer is
	// allowed."
	TransactionId types.IdentifierString36
	// AllowedEnergyTransfer is allowedEnergyTransfer,
	// [types.EnergyTransferModeEnumType], 1..*. Spec: "Required. Modes of
	// energy transfer that are accepted by CSMS."
	AllowedEnergyTransfer []types.EnergyTransferModeEnumType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyAllowedEnergyTransferRequest message. Spec:
// "(2.1) Message sent by CSMS to update the list of authorized energy services,
// e.g. to allow bidirectional charging for a charging session that is already
// in progress. One example is that the EV has already started a transaction in
// charging-only mode and meanwhile the CSMS has found that this EV is
// authorized by some secondary actor, such as an aggregating party, to use
// bidirectional charging. This message is then used to give the EV the
// opportunity to change energy service from charging-only to bidirectional
// charging. Another example is that the CSMS wishes to change the active energy
// service. This is done by updating the list of authorized energy services and
// omitting the currently active energy service."
//
// Fields: transactionId (identifierString[0..36], 1..1), allowedEnergyTransfer
// ([types.EnergyTransferModeEnumType], 1..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.44.1
// NotifyAllowedEnergyTransferRequest.
type Request struct {
	transactionId         types.IdentifierString36
	allowedEnergyTransfer []types.EnergyTransferModeEnumType
	customData            *types.CustomDataType
}

// NewRequest returns the NotifyAllowedEnergyTransferRequest message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Request. Each Field is the path of the field in the message. The rules:
//   - allowedEnergyTransfer: at least one item (1..*).
//   - allowedEnergyTransfer: each item a value of
//     [types.EnergyTransferModeEnumType] (section 3.37).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"allowedEnergyTransfer",
			"EnergyTransferModeEnumType",
			requestAllowedEnergyTransferRule,
			requestSection,
			len(fields.AllowedEnergyTransfer),
			requestAllowedEnergyTransferMinItems,
			requestAllowedEnergyTransferMaxItems,
		),
		check.EnumItems(
			"allowedEnergyTransfer",
			"EnergyTransferModeEnumType",
			fields.AllowedEnergyTransfer,
			"Enumerations 3.37",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		transactionId:         fields.TransactionId,
		allowedEnergyTransfer: clone.Slice(fields.AllowedEnergyTransfer),
		customData:            clone.Pointer(fields.CustomData),
	}, nil
}

// TransactionId returns transactionId (section 1.44.1): "The transaction for
// which the allowed energy transfer is allowed."
func (r Request) TransactionId() types.IdentifierString36 {
	return r.transactionId
}

// AllowedEnergyTransfer returns a copy of allowedEnergyTransfer (section
// 1.44.1): "Modes of energy transfer that are accepted by CSMS." It copies the
// list on each call: call it once and keep the result.
func (r Request) AllowedEnergyTransfer() []types.EnergyTransferModeEnumType {
	return clone.Slice(r.allowedEnergyTransfer)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
