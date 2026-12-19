package notifyevchargingschedule

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyEVChargingScheduleRequest.
	requestSection = "Messages 1.51.1"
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
	// requestSelectedChargingScheduleIdMin is the smallest value of
	// selectedChargingScheduleId (integer, 0 <= val).
	requestSelectedChargingScheduleIdMin = 0
)

// RequestFields holds the fields of a NotifyEVChargingScheduleRequest message
// (section 1.51.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// TimeBase is timeBase, dateTime, 1..1. Spec: "Required. Periods contained
	// in the charging profile are relative to this point in time."
	TimeBase types.DateTime
	// EvseId is evseId, integer, 1 <= val, 1..1. Spec: "Required. The charging
	// schedule contained in this notification applies to an EVSE. EvseId must
	// be > 0."
	EvseId types.Integer
	// SelectedChargingScheduleId is selectedChargingScheduleId, integer, 0 <=
	// val, 0..1. Spec: "Optional. (2.1) Id of the chargingSchedule that EV
	// selected from the provided ChargingProfile."
	SelectedChargingScheduleId *types.Integer
	// PowerToleranceAcceptance is powerToleranceAcceptance, boolean, 0..1.
	// Spec: "Optional. (2.1) True when power tolerance is accepted by EV. This
	// value is taken from EVPowerProfile.PowerToleranceAcceptance in the ISO
	// 15118-20 PowerDeliverReq message.."
	PowerToleranceAcceptance *bool
	// ChargingSchedule is chargingSchedule, [types.ChargingScheduleType], 1..1.
	// Spec: "Required. Planned energy consumption of the EV over time. Always
	// relative to timeBase."
	ChargingSchedule types.ChargingScheduleType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyEVChargingScheduleRequest message. Spec: "The
// Charging Station uses this message to communicate the charging schedule as
// calculated by the EV to the CSMS."
//
// Fields: timeBase (dateTime, 1..1), evseId (integer, 1 <= val, 1..1),
// selectedChargingScheduleId (integer, 0 <= val, 0..1),
// powerToleranceAcceptance (boolean, 0..1), chargingSchedule
// ([types.ChargingScheduleType], 1..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.51.1
// NotifyEVChargingScheduleRequest.
type Request struct {
	timeBase                   types.DateTime
	evseId                     types.Integer
	selectedChargingScheduleId *types.Integer
	powerToleranceAcceptance   *bool
	chargingSchedule           types.ChargingScheduleType
	customData                 *types.CustomDataType
}

// NewRequest returns the NotifyEVChargingScheduleRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 1 <= val.
//   - selectedChargingScheduleId: integer, 0 <= val.
//   - chargingSchedule: a value built by [types.NewChargingScheduleType], not
//     the zero value ChargingScheduleType{}, which breaks the rules of its
//     type.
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
			"selectedChargingScheduleId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.SelectedChargingScheduleId,
			requestSelectedChargingScheduleIdMin,
			math.MaxInt32,
		),
		check.Class(
			"chargingSchedule",
			fields.ChargingSchedule,
			types.NewChargingScheduleType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		timeBase: fields.TimeBase,
		evseId:   fields.EvseId,
		selectedChargingScheduleId: clone.Pointer(
			fields.SelectedChargingScheduleId,
		),
		powerToleranceAcceptance: clone.Pointer(
			fields.PowerToleranceAcceptance,
		),
		chargingSchedule: fields.ChargingSchedule,
		customData:       clone.Pointer(fields.CustomData),
	}, nil
}

// TimeBase returns timeBase (section 1.51.1): "Periods contained in the
// charging profile are relative to this point in time."
func (r Request) TimeBase() types.DateTime {
	return r.timeBase
}

// EvseId returns evseId (section 1.51.1): "The charging schedule contained in
// this notification applies to an EVSE. EvseId must be > 0."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// SelectedChargingScheduleId returns a copy of selectedChargingScheduleId
// (section 1.51.1), or nil if the field is absent: "(2.1) Id of the
// chargingSchedule that EV selected from the provided ChargingProfile."
func (r Request) SelectedChargingScheduleId() *types.Integer {
	return clone.Pointer(r.selectedChargingScheduleId)
}

// PowerToleranceAcceptance returns a copy of powerToleranceAcceptance (section
// 1.51.1), or nil if the field is absent: "(2.1) True when power tolerance is
// accepted by EV. This value is taken from
// EVPowerProfile.PowerToleranceAcceptance in the ISO 15118-20 PowerDeliverReq
// message.."
func (r Request) PowerToleranceAcceptance() *bool {
	return clone.Pointer(r.powerToleranceAcceptance)
}

// ChargingSchedule returns chargingSchedule (section 1.51.1): "Planned energy
// consumption of the EV over time. Always relative to timeBase."
func (r Request) ChargingSchedule() types.ChargingScheduleType {
	return r.chargingSchedule
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
