package setvariablemonitoring

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// SetVariableMonitoringRequest.
	requestSection = "Messages 1.80.1"
	// requestSetMonitoringDataMinItems is the least number of items of
	// setMonitoringData (1..*).
	requestSetMonitoringDataMinItems = 1
	// requestSetMonitoringDataMaxItems is the largest number of items of
	// setMonitoringData (1..*); 0 means no maximum.
	requestSetMonitoringDataMaxItems = 0
	// requestSetMonitoringDataRule is the description of setMonitoringData in
	// section 1.80.1.
	requestSetMonitoringDataRule = "Required. List of MonitoringData " +
		"containing monitoring settings."
)

// RequestFields holds the fields of a SetVariableMonitoringRequest message
// (section 1.80.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// SetMonitoringData is setMonitoringData, [types.SetMonitoringDataType],
	// 1..*. Spec: "Required. List of MonitoringData containing monitoring
	// settings."
	SetMonitoringData []types.SetMonitoringDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SetVariableMonitoringRequest message. Spec: "This
// contains the field definition of the SetVariableMonitoringRequest PDU sent by
// the CSMS to the Charging Station."
//
// Fields: setMonitoringData ([types.SetMonitoringDataType], 1..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.80.1
// SetVariableMonitoringRequest.
type Request struct {
	setMonitoringData []types.SetMonitoringDataType
	customData        *types.CustomDataType
}

// NewRequest returns the SetVariableMonitoringRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - setMonitoringData: at least one item (1..*).
//   - setMonitoringData: a value built by [types.NewSetMonitoringDataType],
//     not the zero value SetMonitoringDataType{}, which breaks the rules of
//     its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"setMonitoringData",
			"SetMonitoringDataType",
			requestSetMonitoringDataRule,
			requestSection,
			len(fields.SetMonitoringData),
			requestSetMonitoringDataMinItems,
			requestSetMonitoringDataMaxItems,
		),
		check.ClassItems(
			"setMonitoringData",
			fields.SetMonitoringData,
			types.NewSetMonitoringDataType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		setMonitoringData: clone.Slice(fields.SetMonitoringData),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// SetMonitoringData returns a copy of setMonitoringData (section 1.80.1): "List
// of MonitoringData containing monitoring settings." It copies the list on each
// call: call it once and keep the result.
func (r Request) SetMonitoringData() []types.SetMonitoringDataType {
	return clone.Slice(r.setMonitoringData)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
