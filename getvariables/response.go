package getvariables

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// GetVariablesResponse.
	responseSection = "Messages 1.39.2"
	// responseGetVariableResultMinItems is the least number of items of
	// getVariableResult (1..*).
	responseGetVariableResultMinItems = 1
	// responseGetVariableResultMaxItems is the largest number of items of
	// getVariableResult (1..*); 0 means no maximum.
	responseGetVariableResultMaxItems = 0
	// responseGetVariableResultRule is the description of getVariableResult in
	// section 1.39.2.
	responseGetVariableResultRule = "Required. List of requested variables " +
		"and their values."
)

// ResponseFields holds the fields of a GetVariablesResponse message (section
// 1.39.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// GetVariableResult is getVariableResult, [types.GetVariableResultType],
	// 1..*. Spec: "Required. List of requested variables and their values."
	GetVariableResult []types.GetVariableResultType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetVariablesResponse message. Spec: "This contains
// the field definition of the GetVariablesResponse PDU sent by the CSMS to the
// Charging Station in response to GetVariablesRequest."
//
// Fields: getVariableResult ([types.GetVariableResultType], 1..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.39.2
// GetVariablesResponse.
type Response struct {
	getVariableResult []types.GetVariableResultType
	customData        *types.CustomDataType
}

// NewResponse returns the GetVariablesResponse message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Response. Each
// Field is the path of the field in the message. The rules:
//   - getVariableResult: at least one item (1..*).
//   - getVariableResult: a value built by [types.NewGetVariableResultType],
//     not the zero value GetVariableResultType{}, which breaks the rules of
//     its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.Items(
			"getVariableResult",
			"GetVariableResultType",
			responseGetVariableResultRule,
			responseSection,
			len(fields.GetVariableResult),
			responseGetVariableResultMinItems,
			responseGetVariableResultMaxItems,
		),
		check.ClassItems(
			"getVariableResult",
			fields.GetVariableResult,
			types.NewGetVariableResultType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		getVariableResult: clone.Slice(fields.GetVariableResult),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// GetVariableResult returns a copy of getVariableResult (section 1.39.2): "List
// of requested variables and their values." It copies the list on each call:
// call it once and keep the result.
func (r Response) GetVariableResult() []types.GetVariableResultType {
	return clone.Slice(r.getVariableResult)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
