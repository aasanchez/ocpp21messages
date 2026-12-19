package setmonitoringlevel

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// SetMonitoringLevelRequest.
	requestSection = "Messages 1.78.1"
	// requestSeverityType is the type of severity as the spec writes it.
	requestSeverityType = "integer, 0 <= val"
	// requestSeverityRule is the range of severity in section 1.78.1.
	requestSeverityRule = "The severity range is 0-9, with 0 as the " +
		"highest and 9 as the lowest severity level."
	// requestSeverityMin is the smallest value of severity.
	requestSeverityMin = 0
	// requestSeverityMax is the largest value of severity.
	requestSeverityMax = 9
)

// RequestFields holds the fields of a SetMonitoringLevelRequest message
// (section 1.78.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Severity is severity, integer, 0 <= val, 1..1. Spec: "Required. The
	// Charging Station SHALL only report events with a severity number lower
	// than or equal to this severity. The severity range is 0-9, with 0 as the
	// highest and 9 as the lowest severity level. The severity levels have the
	// following meaning: 0-Danger Indicates lives are potentially in danger.
	// Urgent attention is needed and action should be taken immediately.
	// 1-Hardware Failure Indicates that the Charging Station is unable to
	// continue regular operations due to Hardware issues. Action is required.
	// 2-System Failure Indicates that the Charging Station is unable to
	// continue regular operations due to software or minor hardware issues.
	// Action is required. 3-Critical Indicates a critical error. Action is
	// required. 4-Error Indicates a non-urgent error. Action is required.
	// 5-Alert Indicates an alert event. Default severity for any type of
	// monitoring event. 6-Warning Indicates a warning event. Action may be
	// required. 7-Notice Indicates an unusual event. No immediate action is
	// required. 8-Informational Indicates a regular operational event. May be
	// used for reporting, measuring throughput, etc. No action is required.
	// 9-Debug Indicates information useful to developers for debugging, not
	// useful during operations."
	Severity types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SetMonitoringLevelRequest message. Spec: "This
// contains the field definition of the SetMonitoringLevelRequest PDU sent by
// the CSMS to the Charging Station."
//
// Fields: severity (integer, 0 <= val, 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.78.1
// SetMonitoringLevelRequest.
type Request struct {
	severity   types.Integer
	customData *types.CustomDataType
}

// NewRequest returns the SetMonitoringLevelRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - severity: integer from 0 to 9: "The severity range is 0-9, with 0 as
//     the highest and 9 as the lowest severity level."
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"severity",
			requestSeverityType,
			requestSeverityRule,
			requestSection,
			fields.Severity,
			requestSeverityMin,
			requestSeverityMax,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		severity:   fields.Severity,
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Severity returns severity (section 1.78.1): "The Charging Station SHALL only
// report events with a severity number lower than or equal to this severity.
// The severity range is 0-9, with 0 as the highest and 9 as the lowest severity
// level. The severity levels have the following meaning: 0-Danger Indicates
// lives are potentially in danger. Urgent attention is needed and action should
// be taken immediately. 1-Hardware Failure Indicates that the Charging Station
// is unable to continue regular operations due to Hardware issues. Action is
// required. 2-System Failure Indicates that the Charging Station is unable to
// continue regular operations due to software or minor hardware issues. Action
// is required. 3-Critical Indicates a critical error. Action is required.
// 4-Error Indicates a non-urgent error. Action is required. 5-Alert Indicates
// an alert event. Default severity for any type of monitoring event. 6-Warning
// Indicates a warning event. Action may be required. 7-Notice Indicates an
// unusual event. No immediate action is required. 8-Informational Indicates a
// regular operational event. May be used for reporting, measuring throughput,
// etc. No action is required. 9-Debug Indicates information useful to
// developers for debugging, not useful during operations."
func (r Request) Severity() types.Integer {
	return r.severity
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
