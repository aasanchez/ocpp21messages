package setvariables

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// SetVariablesResponse.
	responseSection = "Messages 1.81.2"
	// responseSetVariableResultMinItems is the least number of items of
	// setVariableResult (1..*).
	responseSetVariableResultMinItems = 1
	// responseSetVariableResultMaxItems is the largest number of items of
	// setVariableResult (1..*); 0 means no maximum.
	responseSetVariableResultMaxItems = 0
	// responseSetVariableResultRule is the description of setVariableResult in
	// section 1.81.2.
	responseSetVariableResultRule = "Required. List of result statuses per " +
		"Component-Variable."
)

// ResponseFields holds the fields of a SetVariablesResponse message (section
// 1.81.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// SetVariableResult is setVariableResult, [types.SetVariableResultType],
	// 1..*. Spec: "Required. List of result statuses per Component-Variable."
	SetVariableResult []types.SetVariableResultType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 SetVariablesResponse message. Spec: "This contains
// the field definition of the SetVariablesResponse PDU sent by the Charging
// Station to the CSMS in response to a SetVariablesRequest."
//
// Fields: setVariableResult ([types.SetVariableResultType], 1..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.81.2
// SetVariablesResponse.
type Response struct {
	setVariableResult []types.SetVariableResultType
	customData        *types.CustomDataType
}

// NewResponse returns the SetVariablesResponse message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Response. Each
// Field is the path of the field in the message. The rules:
//   - setVariableResult: at least one item (1..*).
//   - setVariableResult: a value built by [types.NewSetVariableResultType],
//     not the zero value SetVariableResultType{}, which breaks the rules of
//     its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.Items(
			"setVariableResult",
			"SetVariableResultType",
			responseSetVariableResultRule,
			responseSection,
			len(fields.SetVariableResult),
			responseSetVariableResultMinItems,
			responseSetVariableResultMaxItems,
		),
		check.ClassItems(
			"setVariableResult",
			fields.SetVariableResult,
			types.NewSetVariableResultType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		setVariableResult: clone.Slice(fields.SetVariableResult),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// SetVariableResult returns a copy of setVariableResult (section 1.81.2): "List
// of result statuses per Component-Variable." It copies the list on each call:
// call it once and keep the result.
func (r Response) SetVariableResult() []types.SetVariableResultType {
	return clone.Slice(r.setVariableResult)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
