package notifycustomerinformation

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyCustomerInformationRequest.
	requestSection = "Messages 1.46.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestSeqNoMin is the smallest value of seqNo (integer, 0 <= val).
	requestSeqNoMin = 0
	// requestRequestIdMin is the smallest value of requestId (integer, 0 <=
	// val).
	requestRequestIdMin = 0
)

// RequestFields holds the fields of a NotifyCustomerInformationRequest message
// (section 1.46.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Data is data, string[0..512], 1..1. Spec: "Required. (Part of) the
	// requested data. No format specified in which the data is returned. Should
	// be human readable."
	Data types.String512
	// Tbc is tbc, boolean, 0..1. Spec: "Optional. 'to be continued' indicator.
	// Indicates whether another part of the monitoringData follows in an
	// upcoming notifyMonitoringReportRequest message. Default value when
	// omitted is false."
	Tbc *bool
	// SeqNo is seqNo, integer, 0 <= val, 1..1. Spec: "Required. Sequence number
	// of this message. First message starts at 0."
	SeqNo types.Integer
	// GeneratedAt is generatedAt, dateTime, 1..1. Spec: "Required. Timestamp of
	// the moment this message was generated at the Charging Station."
	GeneratedAt types.DateTime
	// RequestId is requestId, integer, 0 <= val, 1..1. Spec: "Required. The Id
	// of the request."
	RequestId types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyCustomerInformationRequest message.
//
// Fields: data (string[0..512], 1..1), tbc (boolean, 0..1), seqNo (integer, 0
// <= val, 1..1), generatedAt (dateTime, 1..1), requestId (integer, 0 <= val,
// 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.46.1
// NotifyCustomerInformationRequest.
type Request struct {
	data        types.String512
	tbc         *bool
	seqNo       types.Integer
	generatedAt types.DateTime
	requestId   types.Integer
	customData  *types.CustomDataType
}

// NewRequest returns the NotifyCustomerInformationRequest message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Request. Each Field is the path of the field in the message. The rules:
//   - seqNo: integer, 0 <= val.
//   - requestId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"seqNo",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.SeqNo,
			requestSeqNoMin,
			math.MaxInt32,
		),
		check.Integer(
			"requestId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.RequestId,
			requestRequestIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		data:        fields.Data,
		tbc:         clone.Pointer(fields.Tbc),
		seqNo:       fields.SeqNo,
		generatedAt: fields.GeneratedAt,
		requestId:   fields.RequestId,
		customData:  clone.Pointer(fields.CustomData),
	}, nil
}

// Data returns data (section 1.46.1): "(Part of) the requested data. No format
// specified in which the data is returned. Should be human readable."
func (r Request) Data() types.String512 {
	return r.data
}

// Tbc returns a copy of tbc (section 1.46.1), or nil if the field is absent:
// "'to be continued' indicator. Indicates whether another part of the
// monitoringData follows in an upcoming notifyMonitoringReportRequest message.
// Default value when omitted is false."
func (r Request) Tbc() *bool {
	return clone.Pointer(r.tbc)
}

// SeqNo returns seqNo (section 1.46.1): "Sequence number of this message. First
// message starts at 0."
func (r Request) SeqNo() types.Integer {
	return r.seqNo
}

// GeneratedAt returns generatedAt (section 1.46.1): "Timestamp of the moment
// this message was generated at the Charging Station."
func (r Request) GeneratedAt() types.DateTime {
	return r.generatedAt
}

// RequestId returns requestId (section 1.46.1): "The Id of the request."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
