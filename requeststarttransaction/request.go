package requeststarttransaction

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// RequestStartTransactionRequest.
	requestSection = "Messages 1.66.1"
	// requestPositiveType is an integer field type as the spec writes it.
	requestPositiveType = "integer, 1 <= val"
	// requestPositiveRule is the range of a requestPositiveType field.
	requestPositiveRule = "1 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 1 <= val).
	requestEvseIdMin = 1
	// requestPurposeRule is the rule of chargingProfile in section 1.66.1.
	requestPurposeRule = "ChargingProfilePurpose MUST be set to TxProfile"
)

// RequestFields holds the fields of a RequestStartTransactionRequest message
// (section 1.66.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// EvseId is evseId, integer, 1 <= val, 0..1. Spec: "Optional. Number of the
	// EVSE on which to start the transaction. EvseId SHALL be > 0"
	EvseId *types.Integer
	// RemoteStartId is remoteStartId, integer, 1..1. Spec: "Required. Id given
	// by the server to this start request. The Charging Station will return
	// this in the TransactionEventRequest, letting the server know which
	// transaction was started for this request. Use to start a transaction."
	RemoteStartId types.Integer
	// IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. The
	// identifier that the Charging Station must use to start a transaction."
	IdToken types.IdTokenType
	// ChargingProfile is chargingProfile, [types.ChargingProfileType], 0..1.
	// Spec: "Optional. Charging Profile to be used by the Charging Station for
	// the requested transaction. ChargingProfilePurpose MUST be set to
	// TxProfile"
	ChargingProfile *types.ChargingProfileType
	// GroupIdToken is groupIdToken, [types.IdTokenType], 0..1. Spec: "Optional.
	// The groupIdToken is only relevant when the transaction is to be started
	// on an EVSE for which a reservation for groupIdToken is active, and the
	// configuration variable AuthorizeRemoteStart = false (otherwise the
	// AuthorizeResponse could return the groupIdToken)."
	GroupIdToken *types.IdTokenType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 RequestStartTransactionRequest message. Spec: "This
// contains the field definitions of the RequestStartTransactionRequest PDU sent
// to Charging Station by CSMS."
//
// Fields: evseId (integer, 1 <= val, 0..1), remoteStartId (integer, 1..1),
// idToken ([types.IdTokenType], 1..1), chargingProfile
// ([types.ChargingProfileType], 0..1), groupIdToken ([types.IdTokenType],
// 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.66.1
// RequestStartTransactionRequest.
type Request struct {
	evseId          *types.Integer
	remoteStartId   types.Integer
	idToken         types.IdTokenType
	chargingProfile *types.ChargingProfileType
	groupIdToken    *types.IdTokenType
	customData      *types.CustomDataType
}

// NewRequest returns the RequestStartTransactionRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 1 <= val.
//   - chargingProfile: a value built by [types.NewChargingProfileType], not
//     the zero value ChargingProfileType{}, which breaks the rules of its
//     type.
//   - chargingProfile: "ChargingProfilePurpose MUST be set to TxProfile".
//     Another purpose gives the Field
//     "chargingProfile.chargingProfilePurpose" and wraps
//     [types.ErrInvalidValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.OptionalInteger(
			"evseId",
			requestPositiveType,
			requestPositiveRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
		check.OptionalClass(
			"chargingProfile",
			fields.ChargingProfile,
			types.NewChargingProfileType,
		),
		checkPurpose(fields.ChargingProfile),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		evseId:          clone.Pointer(fields.EvseId),
		remoteStartId:   fields.RemoteStartId,
		idToken:         fields.IdToken,
		chargingProfile: clone.Pointer(fields.ChargingProfile),
		groupIdToken:    clone.Pointer(fields.GroupIdToken),
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// EvseId returns a copy of evseId (section 1.66.1), or nil if the field is
// absent: "Number of the EVSE on which to start the transaction. EvseId SHALL
// be > 0"
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// RemoteStartId returns remoteStartId (section 1.66.1): "Id given by the server
// to this start request. The Charging Station will return this in the
// TransactionEventRequest, letting the server know which transaction was
// started for this request. Use to start a transaction."
func (r Request) RemoteStartId() types.Integer {
	return r.remoteStartId
}

// IdToken returns idToken (section 1.66.1): "The identifier that the Charging
// Station must use to start a transaction."
func (r Request) IdToken() types.IdTokenType {
	return r.idToken
}

// ChargingProfile returns a copy of chargingProfile (section 1.66.1), or nil if
// the field is absent: "Charging Profile to be used by the Charging Station for
// the requested transaction. ChargingProfilePurpose MUST be set to TxProfile"
func (r Request) ChargingProfile() *types.ChargingProfileType {
	return clone.Pointer(r.chargingProfile)
}

// GroupIdToken returns a copy of groupIdToken (section 1.66.1), or nil if the
// field is absent: "The groupIdToken is only relevant when the transaction is
// to be started on an EVSE for which a reservation for groupIdToken is active,
// and the configuration variable AuthorizeRemoteStart = false (otherwise the
// AuthorizeResponse could return the groupIdToken)."
func (r Request) GroupIdToken() *types.IdTokenType {
	return clone.Pointer(r.groupIdToken)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}

// checkPurpose returns a [*types.ValidationError] when profile is set and its
// ChargingProfilePurpose is not TxProfile (section 1.66.1). The zero
// ChargingProfileType{} has no purpose; [check.OptionalClass] reports it.
func checkPurpose(profile *types.ChargingProfileType) error {
	if profile == nil {
		return nil
	}

	purpose := profile.ChargingProfilePurpose()
	if purpose == "" ||
		purpose == types.ChargingProfilePurposeEnumTypeTxProfile {
		return nil
	}

	return check.Invalid(
		"chargingProfile.chargingProfilePurpose",
		"ChargingProfilePurposeEnumType",
		string(purpose),
		requestPurposeRule,
		requestSection,
	)
}
