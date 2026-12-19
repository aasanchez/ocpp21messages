package getlog

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines GetLogRequest.
	requestSection = "Messages 1.33.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestRetriesMin is the smallest value of retries (integer, 0 <= val).
	requestRetriesMin = 0
	// requestLogTypeRule is the description of logType in section 1.33.1.
	requestLogTypeRule = "Required. This contains the type of log file that " +
		"the Charging Station should send."
)

// RequestFields holds the fields of a GetLogRequest message (section 1.33.1).
// Build each field with its constructor in ocpp21types. Set an optional field
// to nil to leave it absent.
type RequestFields struct {
	// LogType is logType, [types.LogEnumType], 1..1. Spec: "Required. This
	// contains the type of log file that the Charging Station should send."
	LogType types.LogEnumType
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this
	// request"
	RequestId types.Integer
	// Retries is retries, integer, 0 <= val, 0..1. Spec: "Optional. This
	// specifies how many times the Charging Station must retry to upload the
	// log before giving up. If this field is not present, it is left to
	// Charging Station to decide how many times it wants to retry. If the value
	// is 0, it means: no retries."
	Retries *types.Integer
	// RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The
	// interval in seconds after which a retry may be attempted. If this field
	// is not present, it is left to Charging Station to decide how long to wait
	// between attempts."
	RetryInterval *types.Integer
	// Log is log, [types.LogParametersType], 1..1. Spec: "Required. This field
	// specifies the requested log and the location to which the log should be
	// sent."
	Log types.LogParametersType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetLogRequest message. Spec: "This contains the field
// definition of the GetLogRequest PDU sent by the CSMS to the Charging
// Station."
//
// Fields: logType ([types.LogEnumType], 1..1), requestId (integer, 1..1),
// retries (integer, 0 <= val, 0..1), retryInterval (integer, 0..1), log
// ([types.LogParametersType], 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.33.1 GetLogRequest.
type Request struct {
	logType       types.LogEnumType
	requestId     types.Integer
	retries       *types.Integer
	retryInterval *types.Integer
	log           types.LogParametersType
	customData    *types.CustomDataType
}

// NewRequest returns the GetLogRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - logType: required, and a value of [types.LogEnumType] (section 3.57).
//     The empty string wraps [types.ErrEmptyValue].
//   - retries: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"logType",
			"LogEnumType",
			fields.LogType,
			requestLogTypeRule,
			requestSection,
			"Enumerations 3.57",
		),
		check.OptionalInteger(
			"retries",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.Retries,
			requestRetriesMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		logType:       fields.LogType,
		requestId:     fields.RequestId,
		retries:       clone.Pointer(fields.Retries),
		retryInterval: clone.Pointer(fields.RetryInterval),
		log:           fields.Log,
		customData:    clone.Pointer(fields.CustomData),
	}, nil
}

// LogType returns logType (section 1.33.1): "This contains the type of log file
// that the Charging Station should send."
func (r Request) LogType() types.LogEnumType {
	return r.logType
}

// RequestId returns requestId (section 1.33.1): "The Id of this request"
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// Retries returns a copy of retries (section 1.33.1), or nil if the field is
// absent: "This specifies how many times the Charging Station must retry to
// upload the log before giving up. If this field is not present, it is left to
// Charging Station to decide how many times it wants to retry. If the value is
// 0, it means: no retries."
func (r Request) Retries() *types.Integer {
	return clone.Pointer(r.retries)
}

// RetryInterval returns a copy of retryInterval (section 1.33.1), or nil if the
// field is absent: "The interval in seconds after which a retry may be
// attempted. If this field is not present, it is left to Charging Station to
// decide how long to wait between attempts."
func (r Request) RetryInterval() *types.Integer {
	return clone.Pointer(r.retryInterval)
}

// Log returns log (section 1.33.1): "This field specifies the requested log and
// the location to which the log should be sent."
func (r Request) Log() types.LogParametersType {
	return r.log
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
