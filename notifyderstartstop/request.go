package notifyderstartstop

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyDERStartStopRequest.
	requestSection = "Messages 1.48.1"
	// requestSupersededIDsMinItems is the least number of items of
	// supersededIds (0..24).
	requestSupersededIDsMinItems = 0
	// requestSupersededIDsMaxItems is the largest number of items of
	// supersededIds (0..24); 0 means no maximum.
	requestSupersededIDsMaxItems = 24
	// requestSupersededIDsRule is the description of supersededIds in section
	// 1.48.1.
	requestSupersededIDsRule = "Optional. List of controlIds that are " +
		"superseded as a result of this control starting."
)

// RequestFields holds the fields of a NotifyDERStartStopRequest message
// (section 1.48.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// ControlId is controlId, identifierString[0..36], 1..1. Spec: "Required.
	// Id of the started or stopped DER control. Corresponds to the controlId of
	// the SetDERControlRequest."
	ControlId types.IdentifierString36
	// Started is started, boolean, 1..1. Spec: "Required. True if DER control
	// has started. False if it has ended."
	Started bool
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Time of start or
	// end of event."
	Timestamp types.DateTime
	// SupersededIds is supersededIds, identifierString[0..36], 0..24. Spec:
	// "Optional. List of controlIds that are superseded as a result of this
	// control starting."
	SupersededIds []types.IdentifierString36 //nolint:revive // Spec name supersededIds.
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyDERStartStopRequest message.
//
// Fields: controlId (identifierString[0..36], 1..1), started (boolean, 1..1),
// timestamp (dateTime, 1..1), supersededIds (identifierString[0..36], 0..24),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.48.1
// NotifyDERStartStopRequest.
type Request struct {
	controlId     types.IdentifierString36
	started       bool
	timestamp     types.DateTime
	supersededIds []types.IdentifierString36 //nolint:revive // Spec name supersededIds.
	customData    *types.CustomDataType
}

// NewRequest returns the NotifyDERStartStopRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - supersededIds: at most 24 items (0..24).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"supersededIds",
			"identifierString[0..36]",
			requestSupersededIDsRule,
			requestSection,
			len(fields.SupersededIds),
			requestSupersededIDsMinItems,
			requestSupersededIDsMaxItems,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		controlId:     fields.ControlId,
		started:       fields.Started,
		timestamp:     fields.Timestamp,
		supersededIds: clone.Slice(fields.SupersededIds),
		customData:    clone.Pointer(fields.CustomData),
	}, nil
}

// ControlId returns controlId (section 1.48.1): "Id of the started or stopped
// DER control. Corresponds to the controlId of the SetDERControlRequest."
func (r Request) ControlId() types.IdentifierString36 {
	return r.controlId
}

// Started returns started (section 1.48.1): "True if DER control has started.
// False if it has ended."
func (r Request) Started() bool {
	return r.started
}

// Timestamp returns timestamp (section 1.48.1): "Time of start or end of
// event."
func (r Request) Timestamp() types.DateTime {
	return r.timestamp
}

// SupersededIds returns a copy of supersededIds (section 1.48.1): "List of
// controlIds that are superseded as a result of this control starting." It
// copies the list on each call: call it once and keep the result.
func (r Request) SupersededIds() []types.IdentifierString36 { //nolint:revive // Spec name supersededIds.
	return clone.Slice(r.supersededIds)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
