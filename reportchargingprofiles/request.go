package reportchargingprofiles

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// ReportChargingProfilesRequest.
	requestSection = "Messages 1.63.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
	// requestChargingProfileMinItems is the least number of items of
	// chargingProfile (1..*).
	requestChargingProfileMinItems = 1
	// requestChargingProfileMaxItems is the largest number of items of
	// chargingProfile (1..*); 0 means no maximum.
	requestChargingProfileMaxItems = 0
	// requestChargingProfileRule is the description of chargingProfile in
	// section 1.63.1.
	requestChargingProfileRule = "Required. The charging profile as " +
		"configured in the Charging Station."
)

// RequestFields holds the fields of a ReportChargingProfilesRequest message
// (section 1.63.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. Id used to match
	// the GetChargingProfilesRequest message with the resulting
	// ReportChargingProfilesRequest messages. When the CSMS provided a
	// requestId in the GetChargingProfilesRequest, this field SHALL contain the
	// same value."
	RequestId types.Integer
	// ChargingLimitSource is chargingLimitSource, string[0..20], 1..1. Spec:
	// "Required. Source that has installed this charging profile. Values
	// defined in Appendix as ChargingLimitSourceEnumStringType."
	ChargingLimitSource types.String20
	// Tbc is tbc, boolean, 0..1. Spec: "Optional. To Be Continued. Default
	// value when omitted: false. false indicates that there are no further
	// messages as part of this report."
	Tbc *bool
	// EvseId is evseId, integer, 0 <= val, 1..1. Spec: "Required. The evse to
	// which the charging profile applies. If evseId = 0, the message contains
	// an overall limit for the Charging Station."
	EvseId types.Integer
	// ChargingProfile is chargingProfile, [types.ChargingProfileType], 1..*.
	// Spec: "Required. The charging profile as configured in the Charging
	// Station."
	ChargingProfile []types.ChargingProfileType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ReportChargingProfilesRequest message. Spec: "Reports
// charging profiles installed in the Charging Station, as requested via a
// GetChargingProfilesRequest message. The charging profile report can be split
// over multiple ReportChargingProfilesRequest messages, this can be because
// charging profiles for different charging sources need to be reported, or
// because there is just to much data for one message."
//
// Fields: requestId (integer, 1..1), chargingLimitSource (string[0..20], 1..1),
// tbc (boolean, 0..1), evseId (integer, 0 <= val, 1..1), chargingProfile
// ([types.ChargingProfileType], 1..*), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.63.1
// ReportChargingProfilesRequest.
type Request struct {
	requestId           types.Integer
	chargingLimitSource types.String20
	tbc                 *bool
	evseId              types.Integer
	chargingProfile     []types.ChargingProfileType
	customData          *types.CustomDataType
}

// NewRequest returns the ReportChargingProfilesRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 0 <= val.
//   - chargingProfile: at least one item (1..*).
//   - chargingProfile: a value built by [types.NewChargingProfileType], not
//     the zero value ChargingProfileType{}, which breaks the rules of its
//     type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"evseId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
		check.Items(
			"chargingProfile",
			"ChargingProfileType",
			requestChargingProfileRule,
			requestSection,
			len(fields.ChargingProfile),
			requestChargingProfileMinItems,
			requestChargingProfileMaxItems,
		),
		check.ClassItems(
			"chargingProfile",
			fields.ChargingProfile,
			types.NewChargingProfileType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestId:           fields.RequestId,
		chargingLimitSource: fields.ChargingLimitSource,
		tbc:                 clone.Pointer(fields.Tbc),
		evseId:              fields.EvseId,
		chargingProfile:     clone.Slice(fields.ChargingProfile),
		customData:          clone.Pointer(fields.CustomData),
	}, nil
}

// RequestId returns requestId (section 1.63.1): "Id used to match the
// GetChargingProfilesRequest message with the resulting
// ReportChargingProfilesRequest messages. When the CSMS provided a requestId in
// the GetChargingProfilesRequest, this field SHALL contain the same value."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// ChargingLimitSource returns chargingLimitSource (section 1.63.1): "Source
// that has installed this charging profile. Values defined in Appendix as
// ChargingLimitSourceEnumStringType."
func (r Request) ChargingLimitSource() types.String20 {
	return r.chargingLimitSource
}

// Tbc returns a copy of tbc (section 1.63.1), or nil if the field is absent:
// "To Be Continued. Default value when omitted: false. false indicates that
// there are no further messages as part of this report."
func (r Request) Tbc() *bool {
	return clone.Pointer(r.tbc)
}

// EvseId returns evseId (section 1.63.1): "The evse to which the charging
// profile applies. If evseId = 0, the message contains an overall limit for the
// Charging Station."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// ChargingProfile returns a copy of chargingProfile (section 1.63.1): "The
// charging profile as configured in the Charging Station." It copies the list
// on each call: call it once and keep the result.
func (r Request) ChargingProfile() []types.ChargingProfileType {
	return clone.Slice(r.chargingProfile)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
