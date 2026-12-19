package setvariables

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines SetVariablesRequest.
	requestSection = "Messages 1.81.1"
	// requestSetVariableDataMinItems is the least number of items of
	// setVariableData (1..*).
	requestSetVariableDataMinItems = 1
	// requestSetVariableDataMaxItems is the largest number of items of
	// setVariableData (1..*); 0 means no maximum.
	requestSetVariableDataMaxItems = 0
	// requestSetVariableDataRule is the description of setVariableData in
	// section 1.81.1.
	requestSetVariableDataRule = "Required. List of Component-Variable pairs " +
		"and attribute values to set."
)

// RequestFields holds the fields of a SetVariablesRequest message (section
// 1.81.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// SetVariableData is setVariableData, [types.SetVariableDataType], 1..*.
	// Spec: "Required. List of Component-Variable pairs and attribute values to
	// set."
	SetVariableData []types.SetVariableDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SetVariablesRequest message. Spec: "This contains the
// field definition of the SetVariablesRequest PDU sent by the CSMS to the
// Charging Station."
//
// Fields: setVariableData ([types.SetVariableDataType], 1..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.81.1
// SetVariablesRequest.
type Request struct {
	setVariableData []types.SetVariableDataType
	customData      *types.CustomDataType
}

// NewRequest returns the SetVariablesRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - setVariableData: at least one item (1..*).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"setVariableData",
			"SetVariableDataType",
			requestSetVariableDataRule,
			requestSection,
			len(fields.SetVariableData),
			requestSetVariableDataMinItems,
			requestSetVariableDataMaxItems,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		setVariableData: clone.Slice(fields.SetVariableData),
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// SetVariableData returns a copy of setVariableData (section 1.81.1): "List of
// Component-Variable pairs and attribute values to set." It copies the list on
// each call: call it once and keep the result.
func (r Request) SetVariableData() []types.SetVariableDataType {
	return clone.Slice(r.setVariableData)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
