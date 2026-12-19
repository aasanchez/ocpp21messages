package batteryswap

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines BatterySwapRequest.
	requestSection = "Messages 1.4.1"
	// requestBatteryDataMinItems is the least number of items of batteryData
	// (1..*).
	requestBatteryDataMinItems = 1
	// requestBatteryDataMaxItems is the largest number of items of batteryData
	// (1..*); 0 means no maximum.
	requestBatteryDataMaxItems = 0
	// requestEventTypeRule is the description of eventType in section 1.4.1.
	requestEventTypeRule = "Required. Battery in/out"
	// requestBatteryDataRule is the description of batteryData in section
	// 1.4.1.
	requestBatteryDataRule = "Required. Info on batteries inserted or taken " +
		"out."
)

// RequestFields holds the fields of a BatterySwapRequest message (section
// 1.4.1). Build each field with its constructor in ocpp21types. Set an optional
// field to nil to leave it absent.
type RequestFields struct {
	// EventType is eventType, [types.BatterySwapEventEnumType], 1..1. Spec:
	// "Required. Battery in/out"
	EventType types.BatterySwapEventEnumType
	// RequestId is requestId, integer, 1..1. Spec: "Required. RequestId to
	// correlate BatteryIn/Out events and optional RequestBatterySwapRequest."
	RequestId types.Integer
	// IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. Id token
	// of EV Driver"
	IdToken types.IdTokenType
	// BatteryData is batteryData, [types.BatteryDataType], 1..*. Spec:
	// "Required. Info on batteries inserted or taken out."
	BatteryData []types.BatteryDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 BatterySwapRequest message. Spec: "(2.1) Message sent
// by Charging Station when a battery is swapped in or out of a battery swap
// station."
//
// Fields: eventType ([types.BatterySwapEventEnumType], 1..1), requestId
// (integer, 1..1), idToken ([types.IdTokenType], 1..1), batteryData
// ([types.BatteryDataType], 1..*), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.4.1 BatterySwapRequest.
type Request struct {
	eventType   types.BatterySwapEventEnumType
	requestId   types.Integer
	idToken     types.IdTokenType
	batteryData []types.BatteryDataType
	customData  *types.CustomDataType
}

// NewRequest returns the BatterySwapRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - eventType: required, and a value of [types.BatterySwapEventEnumType]
//     (section 3.5). The empty string wraps [types.ErrEmptyValue].
//   - batteryData: at least one item (1..*).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"eventType",
			"BatterySwapEventEnumType",
			fields.EventType,
			requestEventTypeRule,
			requestSection,
			"Enumerations 3.5",
		),
		check.Items(
			"batteryData",
			"BatteryDataType",
			requestBatteryDataRule,
			requestSection,
			len(fields.BatteryData),
			requestBatteryDataMinItems,
			requestBatteryDataMaxItems,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		eventType:   fields.EventType,
		requestId:   fields.RequestId,
		idToken:     fields.IdToken,
		batteryData: clone.Slice(fields.BatteryData),
		customData:  clone.Pointer(fields.CustomData),
	}, nil
}

// EventType returns eventType (section 1.4.1): "Battery in/out"
func (r Request) EventType() types.BatterySwapEventEnumType {
	return r.eventType
}

// RequestId returns requestId (section 1.4.1): "RequestId to correlate
// BatteryIn/Out events and optional RequestBatterySwapRequest."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// IdToken returns idToken (section 1.4.1): "Id token of EV Driver"
func (r Request) IdToken() types.IdTokenType {
	return r.idToken
}

// BatteryData returns a copy of batteryData (section 1.4.1): "Info on batteries
// inserted or taken out." It copies the list on each call: call it once and
// keep the result.
func (r Request) BatteryData() []types.BatteryDataType {
	return clone.Slice(r.batteryData)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
