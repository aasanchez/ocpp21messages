package setmonitoringbase

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// SetMonitoringBaseRequest.
	requestSection = "Messages 1.77.1"
	// requestMonitoringBaseRule is the description of monitoringBase in section
	// 1.77.1.
	requestMonitoringBaseRule = "Required. Specify which monitoring base " +
		"will be set"
)

// RequestFields holds the fields of a SetMonitoringBaseRequest message (section
// 1.77.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// MonitoringBase is monitoringBase, [types.MonitoringBaseEnumType], 1..1.
	// Spec: "Required. Specify which monitoring base will be set"
	MonitoringBase types.MonitoringBaseEnumType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SetMonitoringBaseRequest message. Spec: "This
// contains the field definition of the SetMonitoringBaseRequest PDU sent by the
// CSMS to the Charging Station."
//
// Fields: monitoringBase ([types.MonitoringBaseEnumType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.77.1
// SetMonitoringBaseRequest.
type Request struct {
	monitoringBase types.MonitoringBaseEnumType
	customData     *types.CustomDataType
}

// NewRequest returns the SetMonitoringBaseRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - monitoringBase: required, and a value of [types.MonitoringBaseEnumType]
//     (section 3.66). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"monitoringBase",
			"MonitoringBaseEnumType",
			fields.MonitoringBase,
			requestMonitoringBaseRule,
			requestSection,
			"Enumerations 3.66",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		monitoringBase: fields.MonitoringBase,
		customData:     clone.Pointer(fields.CustomData),
	}, nil
}

// MonitoringBase returns monitoringBase (section 1.77.1): "Specify which
// monitoring base will be set"
func (r Request) MonitoringBase() types.MonitoringBaseEnumType {
	return r.monitoringBase
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
