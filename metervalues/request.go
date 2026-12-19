package metervalues

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines MeterValuesRequest.
	requestSection = "Messages 1.43.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
	// requestMeterValueMinItems is the least number of items of meterValue
	// (1..*).
	requestMeterValueMinItems = 1
	// requestMeterValueMaxItems is the largest number of items of meterValue
	// (1..*); 0 means no maximum.
	requestMeterValueMaxItems = 0
	// requestMeterValueRule is the description of meterValue in section 1.43.1.
	requestMeterValueRule = "Required. The sampled meter values with " +
		"timestamps. The following Configuration Variables are used to " +
		"configure which measurands are sent: - AlignedDataMeasurands - " +
		"AlignedDataUpstreamMeasurands"
)

// RequestFields holds the fields of a MeterValuesRequest message (section
// 1.43.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// EvseId is evseId, integer, 0 <= val, 1..1. Spec: "Required. This contains
	// a number (>0) designating an EVSE of the Charging Station. ‘0’ (zero) is
	// used to designate the main power meter."
	EvseId types.Integer
	// MeterValue is meterValue, [types.MeterValueType], 1..*. Spec: "Required.
	// The sampled meter values with timestamps. The following Configuration
	// Variables are used to configure which measurands are sent: -
	// AlignedDataMeasurands - AlignedDataUpstreamMeasurands"
	MeterValue []types.MeterValueType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 MeterValuesRequest message. Spec: "This contains the
// field definition of the MeterValuesRequest PDU sent by the Charging Station
// to the CSMS. This message might be removed in a future version of OCPP. It
// will be replaced by Device Management Monitoring events."
//
// Fields: evseId (integer, 0 <= val, 1..1), meterValue ([types.MeterValueType],
// 1..*), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.43.1
// MeterValuesRequest.
type Request struct {
	evseId     types.Integer
	meterValue []types.MeterValueType
	customData *types.CustomDataType
}

// NewRequest returns the MeterValuesRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - evseId: integer, 0 <= val.
//   - meterValue: at least one item (1..*).
//   - meterValue: a value built by [types.NewMeterValueType], not the zero
//     value MeterValueType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"evseId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
		check.Items(
			"meterValue",
			"MeterValueType",
			requestMeterValueRule,
			requestSection,
			len(fields.MeterValue),
			requestMeterValueMinItems,
			requestMeterValueMaxItems,
		),
		check.ClassItems(
			"meterValue",
			fields.MeterValue,
			types.NewMeterValueType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		evseId:     fields.EvseId,
		meterValue: clone.Slice(fields.MeterValue),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// EvseId returns evseId (section 1.43.1): "This contains a number (>0)
// designating an EVSE of the Charging Station. ‘0’ (zero) is used to designate
// the main power meter."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// MeterValue returns a copy of meterValue (section 1.43.1): "The sampled meter
// values with timestamps. The following Configuration Variables are used to
// configure which measurands are sent: - AlignedDataMeasurands -
// AlignedDataUpstreamMeasurands" It copies the list on each call: call it once
// and keep the result.
func (r Request) MeterValue() []types.MeterValueType {
	return clone.Slice(r.meterValue)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
