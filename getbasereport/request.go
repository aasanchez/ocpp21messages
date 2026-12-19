package getbasereport

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// GetBaseReportRequest.
	requestSection = "Messages 1.24.1"
	// requestReportBaseRule is the description of reportBase in section 1.24.1.
	requestReportBaseRule = "Required. This field specifies the report base."
)

// RequestFields holds the fields of a GetBaseReportRequest message (section
// 1.24.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of the
	// request."
	RequestId types.Integer
	// ReportBase is reportBase, [types.ReportBaseEnumType], 1..1. Spec:
	// "Required. This field specifies the report base."
	ReportBase types.ReportBaseEnumType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetBaseReportRequest message. Spec: "This contains
// the field definition of the GetBaseReportRequest PDU sent by the CSMS to the
// Charging Station."
//
// Fields: requestId (integer, 1..1), reportBase ([types.ReportBaseEnumType],
// 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.24.1
// GetBaseReportRequest.
type Request struct {
	requestId  types.Integer
	reportBase types.ReportBaseEnumType
	customData *types.CustomDataType
}

// NewRequest returns the GetBaseReportRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - reportBase: required, and a value of [types.ReportBaseEnumType] (section
//     3.86). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"reportBase",
			"ReportBaseEnumType",
			fields.ReportBase,
			requestReportBaseRule,
			requestSection,
			"Enumerations 3.86",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestId:  fields.RequestId,
		reportBase: fields.ReportBase,
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// RequestId returns requestId (section 1.24.1): "The Id of the request."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// ReportBase returns reportBase (section 1.24.1): "This field specifies the
// report base."
func (r Request) ReportBase() types.ReportBaseEnumType {
	return r.reportBase
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
