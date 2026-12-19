package setvariablemonitoring

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// SetVariableMonitoringResponse.
	responseSection = "Messages 1.80.2"
	// responseSetMonitoringResultMinItems is the least number of items of
	// setMonitoringResult (1..*).
	responseSetMonitoringResultMinItems = 1
	// responseSetMonitoringResultMaxItems is the largest number of items of
	// setMonitoringResult (1..*); 0 means no maximum.
	responseSetMonitoringResultMaxItems = 0
	// responseSetMonitoringResultRule is the description of setMonitoringResult
	// in section 1.80.2.
	responseSetMonitoringResultRule = "Required. List of result statuses per " +
		"monitor."
)

// ResponseFields holds the fields of a SetVariableMonitoringResponse message
// (section 1.80.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// SetMonitoringResult is setMonitoringResult,
	// [types.SetMonitoringResultType], 1..*. Spec: "Required. List of result
	// statuses per monitor."
	SetMonitoringResult []types.SetMonitoringResultType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 SetVariableMonitoringResponse message. Spec: "This
// contains the field definition of the SetVariableMonitoringResponse PDU sent
// by the Charging Station to the CSMS in response to a
// SetVariableMonitoringRequest."
//
// Fields: setMonitoringResult ([types.SetMonitoringResultType], 1..*),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.80.2
// SetVariableMonitoringResponse.
type Response struct {
	setMonitoringResult []types.SetMonitoringResultType
	customData          *types.CustomDataType
}

// NewResponse returns the SetVariableMonitoringResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - setMonitoringResult: at least one item (1..*).
//   - setMonitoringResult: a value built by
//     [types.NewSetMonitoringResultType], not the zero value
//     SetMonitoringResultType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.Items(
			"setMonitoringResult",
			"SetMonitoringResultType",
			responseSetMonitoringResultRule,
			responseSection,
			len(fields.SetMonitoringResult),
			responseSetMonitoringResultMinItems,
			responseSetMonitoringResultMaxItems,
		),
		check.ClassItems(
			"setMonitoringResult",
			fields.SetMonitoringResult,
			types.NewSetMonitoringResultType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		setMonitoringResult: clone.Slice(fields.SetMonitoringResult),
		customData:          clone.Pointer(fields.CustomData),
	}, nil
}

// SetMonitoringResult returns a copy of setMonitoringResult (section 1.80.2):
// "List of result statuses per monitor." It copies the list on each call: call
// it once and keep the result.
func (r Response) SetMonitoringResult() []types.SetMonitoringResultType {
	return clone.Slice(r.setMonitoringResult)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
