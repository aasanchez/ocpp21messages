package clearvariablemonitoring

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// ClearVariableMonitoringRequest.
	requestSection = "Messages 1.16.1"
	// requestIdMinItems is the least number of items of id (1..*).
	requestIdMinItems = 1
	// requestIdMaxItems is the largest number of items of id (1..*); 0 means no
	// maximum.
	requestIdMaxItems = 0
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestIdMin is the smallest value of id (integer, 0 <= val).
	requestIdMin = 0
	// requestIdRule is the description of id in section 1.16.1.
	requestIdRule = "Required. List of the monitors to be cleared, " +
		"identified by there Id."
)

// RequestFields holds the fields of a ClearVariableMonitoringRequest message
// (section 1.16.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Id is id, integer, 0 <= val, 1..*. Spec: "Required. List of the monitors
	// to be cleared, identified by there Id."
	Id []types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ClearVariableMonitoringRequest message. Spec: "This
// contains the field definition of the ClearVariableMonitoringRequest PDU sent
// by the CSMS to the Charging Station."
//
// Fields: id (integer, 0 <= val, 1..*), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.16.1
// ClearVariableMonitoringRequest.
type Request struct {
	id         []types.Integer
	customData *types.CustomDataType
}

// NewRequest returns the ClearVariableMonitoringRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - id: at least one item (1..*).
//   - id: integer, 0 <= val for each item.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"id",
			"integer, 0 <= val",
			requestIdRule,
			requestSection,
			len(fields.Id),
			requestIdMinItems,
			requestIdMaxItems,
		),
		check.IntegerItems(
			"id",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.Id,
			requestIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		id:         clone.Slice(fields.Id),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Id returns a copy of id (section 1.16.1): "List of the monitors to be
// cleared, identified by there Id." It copies the list on each call: call it
// once and keep the result.
func (r Request) Id() []types.Integer {
	return clone.Slice(r.id)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
