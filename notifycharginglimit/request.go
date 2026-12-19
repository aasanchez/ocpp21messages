package notifycharginglimit

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyChargingLimitRequest.
	requestSection = "Messages 1.45.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
)

// RequestFields holds the fields of a NotifyChargingLimitRequest message
// (section 1.45.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// EvseId is evseId, integer, 0 <= val, 0..1. Spec: "Optional. The EVSE to
	// which the charging limit is set. If absent or when zero, it applies to
	// the entire Charging Station."
	EvseId *types.Integer
	// ChargingLimit is chargingLimit, [types.ChargingLimitType], 1..1. Spec:
	// "Required. This contains the source of the charging limit and whether it
	// is grid critical."
	ChargingLimit types.ChargingLimitType
	// ChargingSchedule is chargingSchedule, [types.ChargingScheduleType], 0..*.
	// Spec: "Optional. Contains limits for the available power or current over
	// time, as set by the external source."
	ChargingSchedule []types.ChargingScheduleType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyChargingLimitRequest message. Spec: "The
// message NotifyChargingLimitRequest can be used to communicate a charging
// limit, set by an external system on the Charging Station (Not installed by
// the CSO via SetChargingProfileRequest), to the CSMS."
//
// Fields: evseId (integer, 0 <= val, 0..1), chargingLimit
// ([types.ChargingLimitType], 1..1), chargingSchedule
// ([types.ChargingScheduleType], 0..*), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.45.1
// NotifyChargingLimitRequest.
type Request struct {
	evseId           *types.Integer
	chargingLimit    types.ChargingLimitType
	chargingSchedule []types.ChargingScheduleType
	customData       *types.CustomDataType
}

// NewRequest returns the NotifyChargingLimitRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 0 <= val.
//   - chargingSchedule: a value built by [types.NewChargingScheduleType], not
//     the zero value ChargingScheduleType{}, which breaks the rules of its
//     type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.OptionalInteger(
			"evseId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
		check.ClassItems(
			"chargingSchedule",
			fields.ChargingSchedule,
			types.NewChargingScheduleType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		evseId:           clone.Pointer(fields.EvseId),
		chargingLimit:    fields.ChargingLimit,
		chargingSchedule: clone.Slice(fields.ChargingSchedule),
		customData:       clone.Pointer(fields.CustomData),
	}, nil
}

// EvseId returns a copy of evseId (section 1.45.1), or nil if the field is
// absent: "The EVSE to which the charging limit is set. If absent or when zero,
// it applies to the entire Charging Station."
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// ChargingLimit returns chargingLimit (section 1.45.1): "This contains the
// source of the charging limit and whether it is grid critical."
func (r Request) ChargingLimit() types.ChargingLimitType {
	return r.chargingLimit
}

// ChargingSchedule returns a copy of chargingSchedule (section 1.45.1):
// "Contains limits for the available power or current over time, as set by the
// external source." It copies the list on each call: call it once and keep the
// result.
func (r Request) ChargingSchedule() []types.ChargingScheduleType {
	return clone.Slice(r.chargingSchedule)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
