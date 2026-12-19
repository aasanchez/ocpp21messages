package getreport

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines GetReportRequest.
	requestSection = "Messages 1.36.1"
	// requestComponentCriteriaMinItems is the least number of items of
	// componentCriteria (0..4).
	requestComponentCriteriaMinItems = 0
	// requestComponentCriteriaMaxItems is the largest number of items of
	// componentCriteria (0..4); 0 means no maximum.
	requestComponentCriteriaMaxItems = 4
	// requestComponentCriteriaRule is the description of componentCriteria in
	// section 1.36.1.
	requestComponentCriteriaRule = "Optional. This field contains criteria " +
		"for components for which a report is requested"
)

// RequestFields holds the fields of a GetReportRequest message (section
// 1.36.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of the
	// request."
	RequestId types.Integer
	// ComponentCriteria is componentCriteria,
	// [types.ComponentCriterionEnumType], 0..4. Spec: "Optional. This field
	// contains criteria for components for which a report is requested"
	ComponentCriteria []types.ComponentCriterionEnumType
	// ComponentVariable is componentVariable, [types.ComponentVariableType],
	// 0..*. Spec: "Optional. This field specifies the components and variables
	// for which a report is requested."
	ComponentVariable []types.ComponentVariableType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetReportRequest message. Spec: "This contains the
// field definition of the GetReportRequest PDU sent by the CSMS to the Charging
// Station."
//
// Fields: requestId (integer, 1..1), componentCriteria
// ([types.ComponentCriterionEnumType], 0..4), componentVariable
// ([types.ComponentVariableType], 0..*), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.36.1 GetReportRequest.
type Request struct {
	requestId         types.Integer
	componentCriteria []types.ComponentCriterionEnumType
	componentVariable []types.ComponentVariableType
	customData        *types.CustomDataType
}

// NewRequest returns the GetReportRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - componentCriteria: at most 4 items (0..4).
//   - componentCriteria: each item a value of
//     [types.ComponentCriterionEnumType] (section 3.23).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"componentCriteria",
			"ComponentCriterionEnumType",
			requestComponentCriteriaRule,
			requestSection,
			len(fields.ComponentCriteria),
			requestComponentCriteriaMinItems,
			requestComponentCriteriaMaxItems,
		),
		check.EnumItems(
			"componentCriteria",
			"ComponentCriterionEnumType",
			fields.ComponentCriteria,
			"Enumerations 3.23",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestId:         fields.RequestId,
		componentCriteria: clone.Slice(fields.ComponentCriteria),
		componentVariable: clone.Slice(fields.ComponentVariable),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// RequestId returns requestId (section 1.36.1): "The Id of the request."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// ComponentCriteria returns a copy of componentCriteria (section 1.36.1): "This
// field contains criteria for components for which a report is requested" It
// copies the list on each call: call it once and keep the result.
func (r Request) ComponentCriteria() []types.ComponentCriterionEnumType {
	return clone.Slice(r.componentCriteria)
}

// ComponentVariable returns a copy of componentVariable (section 1.36.1): "This
// field specifies the components and variables for which a report is
// requested." It copies the list on each call: call it once and keep the
// result.
func (r Request) ComponentVariable() []types.ComponentVariableType {
	return clone.Slice(r.componentVariable)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
