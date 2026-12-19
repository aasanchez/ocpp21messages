package changeavailability

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// ChangeAvailabilityRequest.
	requestSection = "Messages 1.8.1"
	// requestOperationalStatusRule is the description of operationalStatus in
	// section 1.8.1.
	requestOperationalStatusRule = "Required. This contains the type of " +
		"availability change that the Charging Station should perform."
)

// RequestFields holds the fields of a ChangeAvailabilityRequest message
// (section 1.8.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// OperationalStatus is operationalStatus,
	// [types.OperationalStatusEnumType], 1..1. Spec: "Required. This contains
	// the type of availability change that the Charging Station should
	// perform."
	OperationalStatus types.OperationalStatusEnumType
	// Evse is evse, [types.EVSEType], 0..1. Spec: "Optional. Contains Id’s to
	// designate a specific EVSE/connector by index numbers. When omitted, the
	// message refers to the Charging Station as a whole."
	Evse *types.EVSEType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ChangeAvailabilityRequest message. Spec: "This
// contains the field definition of the ChangeAvailabilityRequest PDU sent by
// the CSMS to the Charging Station."
//
// Fields: operationalStatus ([types.OperationalStatusEnumType], 1..1), evse
// ([types.EVSEType], 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.8.1
// ChangeAvailabilityRequest.
type Request struct {
	operationalStatus types.OperationalStatusEnumType
	evse              *types.EVSEType
	customData        *types.CustomDataType
}

// NewRequest returns the ChangeAvailabilityRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - operationalStatus: required, and a value of
//     [types.OperationalStatusEnumType] (section 3.74). The empty string wraps
//     [types.ErrEmptyValue].
//   - evse: a value built by [types.NewEVSEType], not the zero value
//     EVSEType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"operationalStatus",
			"OperationalStatusEnumType",
			fields.OperationalStatus,
			requestOperationalStatusRule,
			requestSection,
			"Enumerations 3.74",
		),
		check.OptionalClass(
			"evse",
			fields.Evse,
			types.NewEVSEType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		operationalStatus: fields.OperationalStatus,
		evse:              clone.Pointer(fields.Evse),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// OperationalStatus returns operationalStatus (section 1.8.1): "This contains
// the type of availability change that the Charging Station should perform."
func (r Request) OperationalStatus() types.OperationalStatusEnumType {
	return r.operationalStatus
}

// Evse returns a copy of evse (section 1.8.1), or nil if the field is absent:
// "Contains Id’s to designate a specific EVSE/connector by index numbers. When
// omitted, the message refers to the Charging Station as a whole."
func (r Request) Evse() *types.EVSEType {
	return clone.Pointer(r.evse)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
