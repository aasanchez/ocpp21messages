package heartbeat

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// ResponseFields holds the fields of a HeartbeatResponse message (section
// 1.40.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// CurrentTime is currentTime, dateTime, 1..1. Spec: "Required. Contains the
	// current time of the CSMS."
	CurrentTime types.DateTime
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 HeartbeatResponse message. Spec: "This contains the
// field definition of the HeartbeatResponse PDU sent by the CSMS to the
// Charging Station in response to a HeartbeatRequest."
//
// Fields: currentTime (dateTime, 1..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.40.2 HeartbeatResponse.
type Response struct {
	currentTime types.DateTime
	customData  *types.CustomDataType
}

// NewResponse returns the HeartbeatResponse message with the given fields.
// Section 1.40.2 states no rule beyond the rules of the field types, which
// their constructors in ocpp21types check, so NewResponse cannot fail and
// returns no error.
func NewResponse(fields ResponseFields) Response {
	return Response{
		currentTime: fields.CurrentTime,
		customData:  clone.Pointer(fields.CustomData),
	}
}

// CurrentTime returns currentTime (section 1.40.2): "Contains the current time
// of the CSMS."
func (r Response) CurrentTime() types.DateTime {
	return r.currentTime
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
