package getmonitoringreport

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// GetMonitoringReportRequest.
	requestSection = "Messages 1.34.1"
	// requestMonitoringCriteriaMinItems is the least number of items of
	// monitoringCriteria (0..3).
	requestMonitoringCriteriaMinItems = 0
	// requestMonitoringCriteriaMaxItems is the largest number of items of
	// monitoringCriteria (0..3); 0 means no maximum.
	requestMonitoringCriteriaMaxItems = 3
	// requestMonitoringCriteriaRule is the description of monitoringCriteria in
	// section 1.34.1.
	requestMonitoringCriteriaRule = "Optional. This field contains criteria " +
		"for components for which a monitoring report is requested"
)

// RequestFields holds the fields of a GetMonitoringReportRequest message
// (section 1.34.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of the
	// request."
	RequestId types.Integer
	// MonitoringCriteria is monitoringCriteria,
	// [types.MonitoringCriterionEnumType], 0..3. Spec: "Optional. This field
	// contains criteria for components for which a monitoring report is
	// requested"
	MonitoringCriteria []types.MonitoringCriterionEnumType
	// ComponentVariable is componentVariable, [types.ComponentVariableType],
	// 0..*. Spec: "Optional. This field specifies the components and variables
	// for which a monitoring report is requested."
	ComponentVariable []types.ComponentVariableType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetMonitoringReportRequest message. Spec: "This
// contains the field definition of the GetMonitoringReportRequest PDU sent by
// the CSMS to the Charging Station."
//
// Fields: requestId (integer, 1..1), monitoringCriteria
// ([types.MonitoringCriterionEnumType], 0..3), componentVariable
// ([types.ComponentVariableType], 0..*), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.34.1
// GetMonitoringReportRequest.
type Request struct {
	requestId          types.Integer
	monitoringCriteria []types.MonitoringCriterionEnumType
	componentVariable  []types.ComponentVariableType
	customData         *types.CustomDataType
}

// NewRequest returns the GetMonitoringReportRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - monitoringCriteria: at most 3 items (0..3).
//   - monitoringCriteria: each item a value of
//     [types.MonitoringCriterionEnumType] (section 3.67).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"monitoringCriteria",
			"MonitoringCriterionEnumType",
			requestMonitoringCriteriaRule,
			requestSection,
			len(fields.MonitoringCriteria),
			requestMonitoringCriteriaMinItems,
			requestMonitoringCriteriaMaxItems,
		),
		check.EnumItems(
			"monitoringCriteria",
			"MonitoringCriterionEnumType",
			fields.MonitoringCriteria,
			"Enumerations 3.67",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestId:          fields.RequestId,
		monitoringCriteria: clone.Slice(fields.MonitoringCriteria),
		componentVariable:  clone.Slice(fields.ComponentVariable),
		customData:         clone.Pointer(fields.CustomData),
	}, nil
}

// RequestId returns requestId (section 1.34.1): "The Id of the request."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// MonitoringCriteria returns a copy of monitoringCriteria (section 1.34.1):
// "This field contains criteria for components for which a monitoring report is
// requested" It copies the list on each call: call it once and keep the result.
func (r Request) MonitoringCriteria() []types.MonitoringCriterionEnumType {
	return clone.Slice(r.monitoringCriteria)
}

// ComponentVariable returns a copy of componentVariable (section 1.34.1): "This
// field specifies the components and variables for which a monitoring report is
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
