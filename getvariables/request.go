package getvariables

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines GetVariablesRequest.
	requestSection = "Messages 1.39.1"
	// requestGetVariableDataMinItems is the least number of items of
	// getVariableData (1..*).
	requestGetVariableDataMinItems = 1
	// requestGetVariableDataMaxItems is the largest number of items of
	// getVariableData (1..*); 0 means no maximum.
	requestGetVariableDataMaxItems = 0
	// requestGetVariableDataRule is the description of getVariableData in
	// section 1.39.1.
	requestGetVariableDataRule = "Required. List of requested variables."
)

// RequestFields holds the fields of a GetVariablesRequest message (section
// 1.39.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// GetVariableData is getVariableData, [types.GetVariableDataType], 1..*.
	// Spec: "Required. List of requested variables."
	GetVariableData []types.GetVariableDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetVariablesRequest message. Spec: "This contains the
// field definition of the GetVariablesRequest PDU sent by the CSMS to the
// Charging Station."
//
// Fields: getVariableData ([types.GetVariableDataType], 1..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.39.1
// GetVariablesRequest.
type Request struct {
	getVariableData []types.GetVariableDataType
	customData      *types.CustomDataType
}

// NewRequest returns the GetVariablesRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - getVariableData: at least one item (1..*).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"getVariableData",
			"GetVariableDataType",
			requestGetVariableDataRule,
			requestSection,
			len(fields.GetVariableData),
			requestGetVariableDataMinItems,
			requestGetVariableDataMaxItems,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		getVariableData: clone.Slice(fields.GetVariableData),
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// GetVariableData returns a copy of getVariableData (section 1.39.1): "List of
// requested variables." It copies the list on each call: call it once and keep
// the result.
func (r Request) GetVariableData() []types.GetVariableDataType {
	return clone.Slice(r.getVariableData)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
