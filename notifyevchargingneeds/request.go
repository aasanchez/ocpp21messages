package notifyevchargingneeds

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyEVChargingNeedsRequest.
	requestSection = "Messages 1.50.1"
	// requestPositiveType is an integer field type as the spec writes it.
	requestPositiveType = "integer, 1 <= val"
	// requestPositiveRule is the range of a requestPositiveType field.
	requestPositiveRule = "1 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 1 <= val).
	requestEvseIdMin = 1
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestMaxScheduleTuplesMin is the smallest value of maxScheduleTuples
	// (integer, 0 <= val).
	requestMaxScheduleTuplesMin = 0
)

// RequestFields holds the fields of a NotifyEVChargingNeedsRequest message
// (section 1.50.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// EvseId is evseId, integer, 1 <= val, 1..1. Spec: "Required. Defines the
	// EVSE and connector to which the EV is connected. EvseId may not be 0."
	EvseId types.Integer
	// MaxScheduleTuples is maxScheduleTuples, integer, 0 <= val, 0..1. Spec:
	// "Optional. Contains the maximum elements the EV supports for: - ISO
	// 15118-2: schedule tuples in SASchedule (both Pmax and Tariff). - ISO
	// 15118-20: PowerScheduleEntry, PriceRule and PriceLevelScheduleEntries."
	MaxScheduleTuples *types.Integer
	// Timestamp is timestamp, dateTime, 0..1. Spec: "Optional. (2.1) Time when
	// EV charging needs were received. Field can be added when charging station
	// was offline when charging needs were received."
	Timestamp *types.DateTime
	// ChargingNeeds is chargingNeeds, [types.ChargingNeedsType], 1..1. Spec:
	// "Required. The characteristics of the energy delivery required."
	ChargingNeeds types.ChargingNeedsType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyEVChargingNeedsRequest message. Spec: "The
// Charging Station uses this message to communicate the charging needs as
// calculated by the EV to the CSMS."
//
// Fields: evseId (integer, 1 <= val, 1..1), maxScheduleTuples (integer, 0 <=
// val, 0..1), timestamp (dateTime, 0..1), chargingNeeds
// ([types.ChargingNeedsType], 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.50.1
// NotifyEVChargingNeedsRequest.
type Request struct {
	evseId            types.Integer
	maxScheduleTuples *types.Integer
	timestamp         *types.DateTime
	chargingNeeds     types.ChargingNeedsType
	customData        *types.CustomDataType
}

// NewRequest returns the NotifyEVChargingNeedsRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 1 <= val.
//   - maxScheduleTuples: integer, 0 <= val.
//   - chargingNeeds: a value built by [types.NewChargingNeedsType], not the
//     zero value ChargingNeedsType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"evseId",
			requestPositiveType,
			requestPositiveRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
		check.OptionalInteger(
			"maxScheduleTuples",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.MaxScheduleTuples,
			requestMaxScheduleTuplesMin,
			math.MaxInt32,
		),
		check.Class(
			"chargingNeeds",
			fields.ChargingNeeds,
			types.NewChargingNeedsType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		evseId:            fields.EvseId,
		maxScheduleTuples: clone.Pointer(fields.MaxScheduleTuples),
		timestamp:         clone.Pointer(fields.Timestamp),
		chargingNeeds:     fields.ChargingNeeds,
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// EvseId returns evseId (section 1.50.1): "Defines the EVSE and connector to
// which the EV is connected. EvseId may not be 0."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// MaxScheduleTuples returns a copy of maxScheduleTuples (section 1.50.1), or
// nil if the field is absent: "Contains the maximum elements the EV supports
// for: - ISO 15118-2: schedule tuples in SASchedule (both Pmax and Tariff). -
// ISO 15118-20: PowerScheduleEntry, PriceRule and PriceLevelScheduleEntries."
func (r Request) MaxScheduleTuples() *types.Integer {
	return clone.Pointer(r.maxScheduleTuples)
}

// Timestamp returns a copy of timestamp (section 1.50.1), or nil if the field
// is absent: "(2.1) Time when EV charging needs were received. Field can be
// added when charging station was offline when charging needs were received."
func (r Request) Timestamp() *types.DateTime {
	return clone.Pointer(r.timestamp)
}

// ChargingNeeds returns chargingNeeds (section 1.50.1): "The characteristics of
// the energy delivery required."
func (r Request) ChargingNeeds() types.ChargingNeedsType {
	return r.chargingNeeds
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
