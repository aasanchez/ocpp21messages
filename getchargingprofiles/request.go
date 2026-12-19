package getchargingprofiles

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// GetChargingProfilesRequest.
	requestSection = "Messages 1.27.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
)

// RequestFields holds the fields of a GetChargingProfilesRequest message
// (section 1.27.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. Reference
	// identification that is to be used by the Charging Station in the
	// ReportChargingProfilesRequest when provided."
	RequestId types.Integer
	// EvseId is evseId, integer, 0 <= val, 0..1. Spec: "Optional. For which
	// EVSE installed charging profiles SHALL be reported. If 0, only charging
	// profiles installed on the Charging Station itself (the grid connection)
	// SHALL be reported. If omitted, all installed charging profiles SHALL be
	// reported. Reported charging profiles SHALL match the criteria in field
	// chargingProfile."
	EvseId *types.Integer
	// ChargingProfile is chargingProfile, [types.ChargingProfileCriterionType],
	// 1..1. Spec: "Required. Specifies the charging profile."
	ChargingProfile types.ChargingProfileCriterionType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetChargingProfilesRequest message. Spec: "The
// message GetChargingProfilesRequest can be used by the CSMS to request
// installed charging profiles from the Charging Station. The charging profiles
// will then be reported by the Charging Station via
// ReportChargingProfilesRequest messages."
//
// Fields: requestId (integer, 1..1), evseId (integer, 0 <= val, 0..1),
// chargingProfile ([types.ChargingProfileCriterionType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.27.1
// GetChargingProfilesRequest.
type Request struct {
	requestId       types.Integer
	evseId          *types.Integer
	chargingProfile types.ChargingProfileCriterionType
	customData      *types.CustomDataType
}

// NewRequest returns the GetChargingProfilesRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.OptionalInteger(
			"evseId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestId:       fields.RequestId,
		evseId:          clone.Pointer(fields.EvseId),
		chargingProfile: fields.ChargingProfile,
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// RequestId returns requestId (section 1.27.1): "Reference identification that
// is to be used by the Charging Station in the ReportChargingProfilesRequest
// when provided."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// EvseId returns a copy of evseId (section 1.27.1), or nil if the field is
// absent: "For which EVSE installed charging profiles SHALL be reported. If 0,
// only charging profiles installed on the Charging Station itself (the grid
// connection) SHALL be reported. If omitted, all installed charging profiles
// SHALL be reported. Reported charging profiles SHALL match the criteria in
// field chargingProfile."
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// ChargingProfile returns chargingProfile (section 1.27.1): "Specifies the
// charging profile."
func (r Request) ChargingProfile() types.ChargingProfileCriterionType {
	return r.chargingProfile
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
