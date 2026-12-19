package transactionevent

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// TransactionEventResponse.
	responseSection = "Messages 1.84.2"
	// responseUpdatedPersonalMessageExtraMinItems is the least number of items
	// of updatedPersonalMessageExtra (0..4).
	responseUpdatedPersonalMessageExtraMinItems = 0
	// responseUpdatedPersonalMessageExtraMaxItems is the largest number of
	// items of updatedPersonalMessageExtra (0..4); 0 means no maximum.
	responseUpdatedPersonalMessageExtraMaxItems = 4
	// responseUpdatedPersonalMessageExtraRule is the description of
	// updatedPersonalMessageExtra in section 1.84.2.
	responseUpdatedPersonalMessageExtraRule = "Optional. (2.1) Additional " +
		"languages besides the default language in updatedPersonalMessage."
	// responseChargingPriorityType is the type of chargingPriority as the spec
	// writes it.
	responseChargingPriorityType = "integer"
	// responseChargingPriorityRule is the range of chargingPriority in section
	// 1.84.2.
	responseChargingPriorityRule = "The range is from -9 to 9."
	// responseChargingPriorityMin is the smallest value of chargingPriority.
	responseChargingPriorityMin = -9
	// responseChargingPriorityMax is the largest value of chargingPriority.
	responseChargingPriorityMax = 9
)

// ResponseFields holds the fields of a TransactionEventResponse message
// (section 1.84.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// TotalCost is totalCost, decimal, 0..1. Spec: "Optional. When eventType of
	// TransactionEventRequest is Updated, then this value contains the running
	// cost. When eventType of TransactionEventRequest is Ended, then this
	// contains the final total cost of this transaction, including taxes, in
	// the currency configured with the Configuration Variable: Currency.
	// Absence of this value does not imply that the transaction was free. To
	// indicate a free transaction, the CSMS SHALL send a value of 0.00."
	TotalCost *types.Decimal
	// ChargingPriority is chargingPriority, integer, 0..1. Spec: "Optional.
	// Priority from a business point of view. Default priority is 0, The range
	// is from -9 to 9. Higher values indicate a higher priority. The
	// chargingPriority in TransactionEventResponse is temporarily, so it may
	// not be set in the IdTokenInfoType afterwards. Also the chargingPriority
	// in TransactionEventResponse has a higher priority than the one in
	// IdTokenInfoType."
	ChargingPriority *types.Integer
	// IdTokenInfo is idTokenInfo, [types.IdTokenInfoType], 0..1. Spec:
	// "Optional. This contains information about authorization status, expiry
	// and group id. Is required when the transactionEventRequest contained an
	// idToken."
	IdTokenInfo *types.IdTokenInfoType
	// UpdatedPersonalMessage is updatedPersonalMessage,
	// [types.MessageContentType], 0..1. Spec: "Optional. This can contain
	// updated personal message that can be shown to the EV Driver. This can be
	// used to provide updated tariff information ."
	UpdatedPersonalMessage *types.MessageContentType
	// UpdatedPersonalMessageExtra is updatedPersonalMessageExtra,
	// [types.MessageContentType], 0..4. Spec: "Optional. (2.1) Additional
	// languages besides the default language in updatedPersonalMessage."
	UpdatedPersonalMessageExtra []types.MessageContentType
	// TransactionLimit is transactionLimit, [types.TransactionLimitType], 0..1.
	// Spec: "Optional. (2.1) Maximum cost/energy/time limit allowed for this
	// transaction."
	TransactionLimit *types.TransactionLimitType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 TransactionEventResponse message. Spec: "This
// contains the field definition of the TransactionEventResponse PDU sent by the
// CSMS to the Charging Station in response to a TransactionEventRequest."
//
// Fields: totalCost (decimal, 0..1), chargingPriority (integer, 0..1),
// idTokenInfo ([types.IdTokenInfoType], 0..1), updatedPersonalMessage
// ([types.MessageContentType], 0..1), updatedPersonalMessageExtra
// ([types.MessageContentType], 0..4), transactionLimit
// ([types.TransactionLimitType], 0..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.84.2
// TransactionEventResponse.
type Response struct {
	totalCost                   *types.Decimal
	chargingPriority            *types.Integer
	idTokenInfo                 *types.IdTokenInfoType
	updatedPersonalMessage      *types.MessageContentType
	updatedPersonalMessageExtra []types.MessageContentType
	transactionLimit            *types.TransactionLimitType
	customData                  *types.CustomDataType
}

// NewResponse returns the TransactionEventResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - chargingPriority: integer from -9 to 9: "The range is from -9 to 9."
//   - idTokenInfo: a value built by [types.NewIdTokenInfoType], not the zero
//     value IdTokenInfoType{}, which breaks the rules of its type.
//   - updatedPersonalMessage: a value built by [types.NewMessageContentType],
//     not the zero value MessageContentType{}, which breaks the rules of its
//     type.
//   - updatedPersonalMessageExtra: at most 4 items (0..4).
//   - updatedPersonalMessageExtra: a value built by
//     [types.NewMessageContentType], not the zero value MessageContentType{},
//     which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.OptionalInteger(
			"chargingPriority",
			responseChargingPriorityType,
			responseChargingPriorityRule,
			responseSection,
			fields.ChargingPriority,
			responseChargingPriorityMin,
			responseChargingPriorityMax,
		),
		check.OptionalClass(
			"idTokenInfo",
			fields.IdTokenInfo,
			types.NewIdTokenInfoType,
		),
		check.OptionalClass(
			"updatedPersonalMessage",
			fields.UpdatedPersonalMessage,
			types.NewMessageContentType,
		),
		check.Items(
			"updatedPersonalMessageExtra",
			"MessageContentType",
			responseUpdatedPersonalMessageExtraRule,
			responseSection,
			len(fields.UpdatedPersonalMessageExtra),
			responseUpdatedPersonalMessageExtraMinItems,
			responseUpdatedPersonalMessageExtraMaxItems,
		),
		check.ClassItems(
			"updatedPersonalMessageExtra",
			fields.UpdatedPersonalMessageExtra,
			types.NewMessageContentType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		totalCost:        clone.Pointer(fields.TotalCost),
		chargingPriority: clone.Pointer(fields.ChargingPriority),
		idTokenInfo:      clone.Pointer(fields.IdTokenInfo),
		updatedPersonalMessage: clone.Pointer(
			fields.UpdatedPersonalMessage,
		),
		updatedPersonalMessageExtra: clone.Slice(
			fields.UpdatedPersonalMessageExtra,
		),
		transactionLimit: clone.Pointer(fields.TransactionLimit),
		customData:       clone.Pointer(fields.CustomData),
	}, nil
}

// TotalCost returns a copy of totalCost (section 1.84.2), or nil if the field
// is absent: "When eventType of TransactionEventRequest is Updated, then this
// value contains the running cost. When eventType of TransactionEventRequest is
// Ended, then this contains the final total cost of this transaction, including
// taxes, in the currency configured with the Configuration Variable: Currency.
// Absence of this value does not imply that the transaction was free. To
// indicate a free transaction, the CSMS SHALL send a value of 0.00."
func (r Response) TotalCost() *types.Decimal {
	return clone.Pointer(r.totalCost)
}

// ChargingPriority returns a copy of chargingPriority (section 1.84.2), or nil
// if the field is absent: "Priority from a business point of view. Default
// priority is 0, The range is from -9 to 9. Higher values indicate a higher
// priority. The chargingPriority in TransactionEventResponse is temporarily, so
// it may not be set in the IdTokenInfoType afterwards. Also the
// chargingPriority in TransactionEventResponse has a higher priority than the
// one in IdTokenInfoType."
func (r Response) ChargingPriority() *types.Integer {
	return clone.Pointer(r.chargingPriority)
}

// IdTokenInfo returns a copy of idTokenInfo (section 1.84.2), or nil if the
// field is absent: "This contains information about authorization status,
// expiry and group id. Is required when the transactionEventRequest contained
// an idToken."
func (r Response) IdTokenInfo() *types.IdTokenInfoType {
	return clone.Pointer(r.idTokenInfo)
}

// UpdatedPersonalMessage returns a copy of updatedPersonalMessage (section
// 1.84.2), or nil if the field is absent: "This can contain updated personal
// message that can be shown to the EV Driver. This can be used to provide
// updated tariff information ."
func (r Response) UpdatedPersonalMessage() *types.MessageContentType {
	return clone.Pointer(r.updatedPersonalMessage)
}

// UpdatedPersonalMessageExtra returns a copy of updatedPersonalMessageExtra
// (section 1.84.2): "(2.1) Additional languages besides the default language in
// updatedPersonalMessage." It copies the list on each call: call it once and
// keep the result.
func (r Response) UpdatedPersonalMessageExtra() []types.MessageContentType {
	return clone.Slice(r.updatedPersonalMessageExtra)
}

// TransactionLimit returns a copy of transactionLimit (section 1.84.2), or nil
// if the field is absent: "(2.1) Maximum cost/energy/time limit allowed for
// this transaction."
func (r Response) TransactionLimit() *types.TransactionLimitType {
	return clone.Pointer(r.transactionLimit)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
