package clearchargingprofile

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a ClearChargingProfileRequest message
// (section 1.11.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// ChargingProfileId is chargingProfileId, integer, 0..1. Spec: "Optional.
	// The Id of the charging profile to clear."
	ChargingProfileId *types.Integer
	// ChargingProfileCriteria is chargingProfileCriteria,
	// [types.ClearChargingProfileType], 0..1. Spec: "Optional. Specifies the
	// charging profile."
	ChargingProfileCriteria *types.ClearChargingProfileType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ClearChargingProfileRequest message. Spec: "This
// contains the field definition of the ClearChargingProfileRequest PDU sent by
// the CSMS to the Charging Station. The CSMS can use this message to clear
// (remove) either a specific charging profile (denoted by id) or a selection of
// charging profiles that match with the values of the optional evse, stackLevel
// and ChargingProfilePurpose fields."
//
// Fields: chargingProfileId (integer, 0..1), chargingProfileCriteria
// ([types.ClearChargingProfileType], 0..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.11.1
// ClearChargingProfileRequest.
type Request struct {
	chargingProfileId       *types.Integer
	chargingProfileCriteria *types.ClearChargingProfileType
	customData              *types.CustomDataType
}

// NewRequest returns the ClearChargingProfileRequest message with the given
// fields. Section 1.11.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		chargingProfileId:       clone.Pointer(fields.ChargingProfileId),
		chargingProfileCriteria: clone.Pointer(fields.ChargingProfileCriteria),
		customData:              clone.Pointer(fields.CustomData),
	}
}

// ChargingProfileId returns a copy of chargingProfileId (section 1.11.1), or
// nil if the field is absent: "The Id of the charging profile to clear."
func (r Request) ChargingProfileId() *types.Integer {
	return clone.Pointer(r.chargingProfileId)
}

// ChargingProfileCriteria returns a copy of chargingProfileCriteria (section
// 1.11.1), or nil if the field is absent: "Specifies the charging profile."
func (r Request) ChargingProfileCriteria() *types.ClearChargingProfileType {
	return clone.Pointer(r.chargingProfileCriteria)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
