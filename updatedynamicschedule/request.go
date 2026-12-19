package updatedynamicschedule

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of an UpdateDynamicScheduleRequest message
// (section 1.88.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// ChargingProfileId is chargingProfileId, integer, 1..1. Spec: "Required.
	// Id of charging profile to update."
	ChargingProfileId types.Integer
	// ScheduleUpdate is scheduleUpdate, [types.ChargingScheduleUpdateType],
	// 1..1. Spec: "Required. Updated values for charging schedule period."
	ScheduleUpdate types.ChargingScheduleUpdateType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 UpdateDynamicScheduleRequest message. Spec: "(2.1)
// This message is used to update a setpoint or limit in a dynamic charging
// profile. Id of dynamic charging profile to update."
//
// Fields: chargingProfileId (integer, 1..1), scheduleUpdate
// ([types.ChargingScheduleUpdateType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.88.1
// UpdateDynamicScheduleRequest.
type Request struct {
	chargingProfileId types.Integer
	scheduleUpdate    types.ChargingScheduleUpdateType
	customData        *types.CustomDataType
}

// NewRequest returns the UpdateDynamicScheduleRequest message with the given
// fields. Section 1.88.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		chargingProfileId: fields.ChargingProfileId,
		scheduleUpdate:    fields.ScheduleUpdate,
		customData:        clone.Pointer(fields.CustomData),
	}
}

// ChargingProfileId returns chargingProfileId (section 1.88.1): "Id of charging
// profile to update."
func (r Request) ChargingProfileId() types.Integer {
	return r.chargingProfileId
}

// ScheduleUpdate returns scheduleUpdate (section 1.88.1): "Updated values for
// charging schedule period."
func (r Request) ScheduleUpdate() types.ChargingScheduleUpdateType {
	return r.scheduleUpdate
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
