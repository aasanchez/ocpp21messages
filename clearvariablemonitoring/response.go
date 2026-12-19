package clearvariablemonitoring

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// ClearVariableMonitoringResponse.
	responseSection = "Messages 1.16.2"
	// responseClearMonitoringResultMinItems is the least number of items of
	// clearMonitoringResult (1..*).
	responseClearMonitoringResultMinItems = 1
	// responseClearMonitoringResultMaxItems is the largest number of items of
	// clearMonitoringResult (1..*); 0 means no maximum.
	responseClearMonitoringResultMaxItems = 0
	// responseClearMonitoringResultRule is the description of
	// clearMonitoringResult in section 1.16.2.
	responseClearMonitoringResultRule = "Required. List of status per " +
		"monitor."
)

// ResponseFields holds the fields of a ClearVariableMonitoringResponse message
// (section 1.16.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// ClearMonitoringResult is clearMonitoringResult,
	// [types.ClearMonitoringResultType], 1..*. Spec: "Required. List of status
	// per monitor."
	ClearMonitoringResult []types.ClearMonitoringResultType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 ClearVariableMonitoringResponse message. Spec: "This
// contains the field definition of the ClearVariableMonitoringResponse PDU sent
// by the Charging Station to the CSMS."
//
// Fields: clearMonitoringResult ([types.ClearMonitoringResultType], 1..*),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.16.2
// ClearVariableMonitoringResponse.
type Response struct {
	clearMonitoringResult []types.ClearMonitoringResultType
	customData            *types.CustomDataType
}

// NewResponse returns the ClearVariableMonitoringResponse message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Response. Each Field is the path of the field in the message. The rules:
//   - clearMonitoringResult: at least one item (1..*).
//   - clearMonitoringResult: a value built by
//     [types.NewClearMonitoringResultType], not the zero value
//     ClearMonitoringResultType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.Items(
			"clearMonitoringResult",
			"ClearMonitoringResultType",
			responseClearMonitoringResultRule,
			responseSection,
			len(fields.ClearMonitoringResult),
			responseClearMonitoringResultMinItems,
			responseClearMonitoringResultMaxItems,
		),
		check.ClassItems(
			"clearMonitoringResult",
			fields.ClearMonitoringResult,
			types.NewClearMonitoringResultType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		clearMonitoringResult: clone.Slice(fields.ClearMonitoringResult),
		customData:            clone.Pointer(fields.CustomData),
	}, nil
}

// ClearMonitoringResult returns a copy of clearMonitoringResult (section
// 1.16.2): "List of status per monitor." It copies the list on each call: call
// it once and keep the result.
func (r Response) ClearMonitoringResult() []types.ClearMonitoringResultType {
	return clone.Slice(r.clearMonitoringResult)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
