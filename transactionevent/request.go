package transactionevent

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// TransactionEventRequest.
	requestSection = "Messages 1.84.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestSeqNoMin is the smallest value of seqNo (integer, 0 <= val).
	requestSeqNoMin = 0
	// requestRange0To3Type is an integer field type as the spec writes it.
	requestRange0To3Type = "integer, 0 <= val <= 3"
	// requestRange0To3Rule is the range of a requestRange0To3Type field.
	requestRange0To3Rule = "0 <= val <= 3"
	// requestNumberOfPhasesUsedMin is the smallest value of numberOfPhasesUsed
	// (integer, 0 <= val <= 3).
	requestNumberOfPhasesUsedMin = 0
	// requestNumberOfPhasesUsedMax is the largest value of numberOfPhasesUsed
	// (integer, 0 <= val <= 3).
	requestNumberOfPhasesUsedMax = 3
	// requestReservationIdMin is the smallest value of reservationId (integer,
	// 0 <= val).
	requestReservationIdMin = 0
	// requestEventTypeRule is the description of eventType in section 1.84.1.
	requestEventTypeRule = "Required. This contains the type of this event. " +
		"The first TransactionEvent of a transaction SHALL contain: " +
		"'Started' The last TransactionEvent of a transaction SHALL contain: " +
		"'Ended' All others SHALL contain: 'Updated'"
	// requestTriggerReasonRule is the description of triggerReason in section
	// 1.84.1.
	requestTriggerReasonRule = "Required. Reason the Charging Station sends " +
		"this message to the CSMS"
)

// RequestFields holds the fields of a TransactionEventRequest message (section
// 1.84.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// EventType is eventType, [types.TransactionEventEnumType], 1..1. Spec:
	// "Required. This contains the type of this event. The first
	// TransactionEvent of a transaction SHALL contain: 'Started' The last
	// TransactionEvent of a transaction SHALL contain: 'Ended' All others SHALL
	// contain: 'Updated'"
	EventType types.TransactionEventEnumType
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. The date and
	// time at which this transaction event occurred."
	Timestamp types.DateTime
	// TriggerReason is triggerReason, [types.TriggerReasonEnumType], 1..1.
	// Spec: "Required. Reason the Charging Station sends this message to the
	// CSMS"
	TriggerReason types.TriggerReasonEnumType
	// SeqNo is seqNo, integer, 0 <= val, 1..1. Spec: "Required. Incremental
	// sequence number, helps with determining if all messages of a transaction
	// have been received."
	SeqNo types.Integer
	// Offline is offline, boolean, 0..1. Spec: "Optional. Indication that this
	// transaction event happened when the Charging Station was offline. Default
	// = false, meaning: the event occurred when the Charging Station was
	// online."
	Offline *bool
	// NumberOfPhasesUsed is numberOfPhasesUsed, integer, 0 <= val <= 3, 0..1.
	// Spec: "Optional. If the Charging Station is able to report the number of
	// phases used, then it SHALL provide it. When omitted the CSMS may be able
	// to determine the number of phases used as follows: 1: The numberPhases in
	// the currently used ChargingSchedule. 2: The number of phases provided via
	// device management."
	NumberOfPhasesUsed *types.Integer
	// CableMaxCurrent is cableMaxCurrent, integer, 0..1. Spec: "Optional. The
	// maximum current of the connected cable in Ampere (A)."
	CableMaxCurrent *types.Integer
	// ReservationId is reservationId, integer, 0 <= val, 0..1. Spec: "Optional.
	// This contains the Id of the reservation that terminates as a result of
	// this transaction."
	ReservationId *types.Integer
	// PreconditioningStatus is preconditioningStatus,
	// [types.PreconditioningStatusEnumType], 0..1. Spec: "Optional. (2.1) The
	// current preconditioning status of the BMS in the EV. Default value is
	// Unknown."
	PreconditioningStatus *types.PreconditioningStatusEnumType
	// EvseSleep is evseSleep, boolean, 0..1. Spec: "Optional. (2.1) True when
	// EVSE electronics are in sleep mode for this transaction. Default value
	// (when absent) is false."
	EvseSleep *bool
	// MeterValue is meterValue, [types.MeterValueType], 0..*. Spec: "Optional.
	// This contains the meter values relevant to the transaction. Depending on
	// the eventType of this TransactionEventRequest the following Configuration
	// Variable is used to configure which measurands are used: Started:
	// SampledDataTxStartedMeasurands Updated: SampledDataTxUpdatedMeasurands
	// and AlignedDataMeasurands Ended: SampledDataTxEndedMeasurands and
	// AlignedDataTxEndedMeasurands"
	MeterValue []types.MeterValueType
	// IdToken is idToken, [types.IdTokenType], 0..1. Spec: "Optional. This
	// contains the identifier for which a transaction is (or will be) started
	// or stopped. Is required when the EV Driver becomes authorized for this
	// transaction and when the EV Driver ends authorization. The IdToken should
	// only be sent once in a TransactionEventRequest for every authorization
	// (for starting or for stopping) done for this transaction, so that CSMS
	// can return the idTokenInfo in the TransactionEventResponse. idToken
	// should not be present in the TransactionEventRequest when a transaction
	// is ended by a RequestStopTransactionRequest or a ResetRequest."
	IdToken *types.IdTokenType
	// Evse is evse, [types.EVSEType], 0..1. Spec: "Optional. This identifies
	// which evse (and connector) of the Charging Station is used."
	Evse *types.EVSEType
	// TransactionInfo is transactionInfo, [types.TransactionType], 1..1. Spec:
	// "Required. Contains transaction specific information."
	TransactionInfo types.TransactionType
	// CostDetails is costDetails, [types.CostDetailsType], 0..1. Spec:
	// "Optional. (2.1) Optional. Only required in
	// TransactionEventRequest('Ended') and only if Charging Station calculated
	// cost locally."
	CostDetails *types.CostDetailsType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 TransactionEventRequest message. Spec: "This section
// contains the field definition of the TransactionEventRequest PDU sent by the
// Charging Station to the CSMS. For each of the eventTypes; Started, Updated
// and Ended, the corresponding cardinality is specified."
//
// Fields: eventType ([types.TransactionEventEnumType], 1..1), timestamp
// (dateTime, 1..1), triggerReason ([types.TriggerReasonEnumType], 1..1), seqNo
// (integer, 0 <= val, 1..1), offline (boolean, 0..1), numberOfPhasesUsed
// (integer, 0 <= val <= 3, 0..1), cableMaxCurrent (integer, 0..1),
// reservationId (integer, 0 <= val, 0..1), preconditioningStatus
// ([types.PreconditioningStatusEnumType], 0..1), evseSleep (boolean, 0..1),
// meterValue ([types.MeterValueType], 0..*), idToken ([types.IdTokenType],
// 0..1), evse ([types.EVSEType], 0..1), transactionInfo
// ([types.TransactionType], 1..1), costDetails ([types.CostDetailsType], 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.84.1
// TransactionEventRequest.
type Request struct {
	eventType             types.TransactionEventEnumType
	timestamp             types.DateTime
	triggerReason         types.TriggerReasonEnumType
	seqNo                 types.Integer
	offline               *bool
	numberOfPhasesUsed    *types.Integer
	cableMaxCurrent       *types.Integer
	reservationId         *types.Integer
	preconditioningStatus *types.PreconditioningStatusEnumType
	evseSleep             *bool
	meterValue            []types.MeterValueType
	idToken               *types.IdTokenType
	evse                  *types.EVSEType
	transactionInfo       types.TransactionType
	costDetails           *types.CostDetailsType
	customData            *types.CustomDataType
}

// NewRequest returns the TransactionEventRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - eventType: required, and a value of [types.TransactionEventEnumType]
//     (section 3.102). The empty string wraps [types.ErrEmptyValue].
//   - triggerReason: required, and a value of [types.TriggerReasonEnumType]
//     (section 3.104). The empty string wraps [types.ErrEmptyValue].
//   - seqNo: integer, 0 <= val.
//   - numberOfPhasesUsed: integer, 0 <= val <= 3.
//   - reservationId: integer, 0 <= val.
//   - preconditioningStatus: a value of [types.PreconditioningStatusEnumType]
//     (section 3.79).
//   - meterValue: a value built by [types.NewMeterValueType], not the zero
//     value MeterValueType{}, which breaks the rules of its type.
//   - evse: a value built by [types.NewEVSEType], not the zero value
//     EVSEType{}, which breaks the rules of its type.
//   - costDetails: a value built by [types.NewCostDetailsType], not the zero
//     value CostDetailsType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
//
//nolint:funlen,revive // One check for each rule of the message.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"eventType",
			"TransactionEventEnumType",
			fields.EventType,
			requestEventTypeRule,
			requestSection,
			"Enumerations 3.102",
		),
		check.RequiredEnum(
			"triggerReason",
			"TriggerReasonEnumType",
			fields.TriggerReason,
			requestTriggerReasonRule,
			requestSection,
			"Enumerations 3.104",
		),
		check.Integer(
			"seqNo",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.SeqNo,
			requestSeqNoMin,
			math.MaxInt32,
		),
		check.OptionalInteger(
			"numberOfPhasesUsed",
			requestRange0To3Type,
			requestRange0To3Rule,
			requestSection,
			fields.NumberOfPhasesUsed,
			requestNumberOfPhasesUsedMin,
			requestNumberOfPhasesUsedMax,
		),
		check.OptionalInteger(
			"reservationId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.ReservationId,
			requestReservationIdMin,
			math.MaxInt32,
		),
		check.OptionalEnum(
			"preconditioningStatus",
			"PreconditioningStatusEnumType",
			fields.PreconditioningStatus,
			"Enumerations 3.79",
		),
		check.ClassItems(
			"meterValue",
			fields.MeterValue,
			types.NewMeterValueType,
		),
		check.OptionalClass(
			"evse",
			fields.Evse,
			types.NewEVSEType,
		),
		check.OptionalClass(
			"costDetails",
			fields.CostDetails,
			types.NewCostDetailsType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		eventType:             fields.EventType,
		timestamp:             fields.Timestamp,
		triggerReason:         fields.TriggerReason,
		seqNo:                 fields.SeqNo,
		offline:               clone.Pointer(fields.Offline),
		numberOfPhasesUsed:    clone.Pointer(fields.NumberOfPhasesUsed),
		cableMaxCurrent:       clone.Pointer(fields.CableMaxCurrent),
		reservationId:         clone.Pointer(fields.ReservationId),
		preconditioningStatus: clone.Pointer(fields.PreconditioningStatus),
		evseSleep:             clone.Pointer(fields.EvseSleep),
		meterValue:            clone.Slice(fields.MeterValue),
		idToken:               clone.Pointer(fields.IdToken),
		evse:                  clone.Pointer(fields.Evse),
		transactionInfo:       fields.TransactionInfo,
		costDetails:           clone.Pointer(fields.CostDetails),
		customData:            clone.Pointer(fields.CustomData),
	}, nil
}

// EventType returns eventType (section 1.84.1): "This contains the type of this
// event. The first TransactionEvent of a transaction SHALL contain: 'Started'
// The last TransactionEvent of a transaction SHALL contain: 'Ended' All others
// SHALL contain: 'Updated'"
func (r Request) EventType() types.TransactionEventEnumType {
	return r.eventType
}

// Timestamp returns timestamp (section 1.84.1): "The date and time at which
// this transaction event occurred."
func (r Request) Timestamp() types.DateTime {
	return r.timestamp
}

// TriggerReason returns triggerReason (section 1.84.1): "Reason the Charging
// Station sends this message to the CSMS"
func (r Request) TriggerReason() types.TriggerReasonEnumType {
	return r.triggerReason
}

// SeqNo returns seqNo (section 1.84.1): "Incremental sequence number, helps
// with determining if all messages of a transaction have been received."
func (r Request) SeqNo() types.Integer {
	return r.seqNo
}

// Offline returns a copy of offline (section 1.84.1), or nil if the field is
// absent: "Indication that this transaction event happened when the Charging
// Station was offline. Default = false, meaning: the event occurred when the
// Charging Station was online."
func (r Request) Offline() *bool {
	return clone.Pointer(r.offline)
}

// NumberOfPhasesUsed returns a copy of numberOfPhasesUsed (section 1.84.1), or
// nil if the field is absent: "If the Charging Station is able to report the
// number of phases used, then it SHALL provide it. When omitted the CSMS may be
// able to determine the number of phases used as follows: 1: The numberPhases
// in the currently used ChargingSchedule. 2: The number of phases provided via
// device management."
func (r Request) NumberOfPhasesUsed() *types.Integer {
	return clone.Pointer(r.numberOfPhasesUsed)
}

// CableMaxCurrent returns a copy of cableMaxCurrent (section 1.84.1), or nil if
// the field is absent: "The maximum current of the connected cable in Ampere
// (A)."
func (r Request) CableMaxCurrent() *types.Integer {
	return clone.Pointer(r.cableMaxCurrent)
}

// ReservationId returns a copy of reservationId (section 1.84.1), or nil if the
// field is absent: "This contains the Id of the reservation that terminates as
// a result of this transaction."
func (r Request) ReservationId() *types.Integer {
	return clone.Pointer(r.reservationId)
}

// PreconditioningStatus returns a copy of preconditioningStatus (section
// 1.84.1), or nil if the field is absent: "(2.1) The current preconditioning
// status of the BMS in the EV. Default value is Unknown."
func (r Request) PreconditioningStatus() *types.PreconditioningStatusEnumType {
	return clone.Pointer(r.preconditioningStatus)
}

// EvseSleep returns a copy of evseSleep (section 1.84.1), or nil if the field
// is absent: "(2.1) True when EVSE electronics are in sleep mode for this
// transaction. Default value (when absent) is false."
func (r Request) EvseSleep() *bool {
	return clone.Pointer(r.evseSleep)
}

// MeterValue returns a copy of meterValue (section 1.84.1): "This contains the
// meter values relevant to the transaction. Depending on the eventType of this
// TransactionEventRequest the following Configuration Variable is used to
// configure which measurands are used: Started: SampledDataTxStartedMeasurands
// Updated: SampledDataTxUpdatedMeasurands and AlignedDataMeasurands Ended:
// SampledDataTxEndedMeasurands and AlignedDataTxEndedMeasurands" It copies the
// list on each call: call it once and keep the result.
func (r Request) MeterValue() []types.MeterValueType {
	return clone.Slice(r.meterValue)
}

// IdToken returns a copy of idToken (section 1.84.1), or nil if the field is
// absent: "This contains the identifier for which a transaction is (or will be)
// started or stopped. Is required when the EV Driver becomes authorized for
// this transaction and when the EV Driver ends authorization. The IdToken
// should only be sent once in a TransactionEventRequest for every authorization
// (for starting or for stopping) done for this transaction, so that CSMS can
// return the idTokenInfo in the TransactionEventResponse. idToken should not be
// present in the TransactionEventRequest when a transaction is ended by a
// RequestStopTransactionRequest or a ResetRequest."
func (r Request) IdToken() *types.IdTokenType {
	return clone.Pointer(r.idToken)
}

// Evse returns a copy of evse (section 1.84.1), or nil if the field is absent:
// "This identifies which evse (and connector) of the Charging Station is used."
func (r Request) Evse() *types.EVSEType {
	return clone.Pointer(r.evse)
}

// TransactionInfo returns transactionInfo (section 1.84.1): "Contains
// transaction specific information."
func (r Request) TransactionInfo() types.TransactionType {
	return r.transactionInfo
}

// CostDetails returns a copy of costDetails (section 1.84.1), or nil if the
// field is absent: "(2.1) Optional. Only required in
// TransactionEventRequest('Ended') and only if Charging Station calculated cost
// locally."
func (r Request) CostDetails() *types.CostDetailsType {
	return clone.Pointer(r.costDetails)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
