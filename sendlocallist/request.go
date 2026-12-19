package sendlocallist

import (
	"errors"
	"slices"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// SendLocalListRequest.
	requestSection = "Messages 1.72.1"
	// requestUpdateTypeRule is the description of updateType in section 1.72.1.
	requestUpdateTypeRule = "Required. This contains the type of update " +
		"(full or differential) of this request."
	// requestUniqueRule is the rule of localAuthorizationList in section
	// 1.72.1.
	requestUniqueRule = "All IdTokens in the localAuthorizationList MUST " +
		"be unique, no duplicate values are allowed."
	// localAuthorizationListField is the spec name of
	// localAuthorizationList.
	localAuthorizationListField = "localAuthorizationList"
	// idTokenPath is the path of idToken inside an item of
	// localAuthorizationList.
	idTokenPath = ".idToken"
	// idTokenType is the OCPP type of idToken.
	idTokenType = "IdTokenType"
)

// RequestFields holds the fields of a SendLocalListRequest message (section
// 1.72.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// VersionNumber is versionNumber, integer, 1..1. Spec: "Required. In case
	// of a full update this is the version number of the full list. In case of
	// a differential update it is the version number of the list after the
	// update has been applied."
	VersionNumber types.Integer
	// UpdateType is updateType, [types.UpdateEnumType], 1..1. Spec: "Required.
	// This contains the type of update (full or differential) of this request."
	UpdateType types.UpdateEnumType
	// LocalAuthorizationList is localAuthorizationList,
	// [types.AuthorizationData], 0..*. Spec: "Optional. This contains the Local
	// Authorization List entries."
	LocalAuthorizationList []types.AuthorizationData
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SendLocalListRequest message. Spec: "This contains
// the field definition of the SendLocalListRequest PDU sent by the CSMS to the
// Charging Station. If no (empty) localAuthorizationList is given and the
// updateType is Full, all IdTokens are removed from the list. Requesting a
// Differential update without or with empty localAuthorizationList will have no
// effect on the list. All IdTokens in the localAuthorizationList MUST be
// unique, no duplicate values are allowed."
//
// Fields: versionNumber (integer, 1..1), updateType ([types.UpdateEnumType],
// 1..1), localAuthorizationList ([types.AuthorizationData], 0..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.72.1
// SendLocalListRequest.
type Request struct {
	versionNumber          types.Integer
	updateType             types.UpdateEnumType
	localAuthorizationList []types.AuthorizationData
	customData             *types.CustomDataType
}

// NewRequest returns the SendLocalListRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - updateType: required, and a value of [types.UpdateEnumType] (section
//     3.107). The empty string wraps [types.ErrEmptyValue].
//   - localAuthorizationList: "All IdTokens in the localAuthorizationList
//     MUST be unique, no duplicate values are allowed." Two IdTokens are the
//     same when their idToken values are equal, compared case-insensitively
//     as identifierString requires, and their types are equal. The error is
//     for the later item, such as "localAuthorizationList[1].idToken", and
//     wraps [types.ErrInvalidValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"updateType",
			"UpdateEnumType",
			fields.UpdateType,
			requestUpdateTypeRule,
			requestSection,
			"Enumerations 3.107",
		),
		checkUnique(fields.LocalAuthorizationList),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		versionNumber:          fields.VersionNumber,
		updateType:             fields.UpdateType,
		localAuthorizationList: clone.Slice(fields.LocalAuthorizationList),
		customData:             clone.Pointer(fields.CustomData),
	}, nil
}

// checkUnique returns a [*types.ValidationError] for each item of list
// whose IdToken an earlier item already has (section 1.72.1).
func checkUnique(list []types.AuthorizationData) error {
	var errs []error

	for index, item := range list {
		idToken := item.IdToken()

		duplicate := slices.ContainsFunc(
			list[:index],
			func(earlier types.AuthorizationData) bool {
				return sameIdToken(earlier.IdToken(), idToken)
			},
		)
		if duplicate {
			errs = append(errs, check.Invalid(
				check.Index(localAuthorizationListField, index)+idTokenPath,
				idTokenType,
				idToken.IdToken().Value(),
				requestUniqueRule,
				requestSection,
			))
		}
	}

	return errors.Join(errs...)
}

// sameIdToken reports whether two IdTokens are the same: equal idToken
// values, compared case-insensitively, and equal types.
func sameIdToken(first, second types.IdTokenType) bool {
	return first.IdToken().Equal(second.IdToken()) &&
		first.Type().Value() == second.Type().Value()
}

// VersionNumber returns versionNumber (section 1.72.1): "In case of a full
// update this is the version number of the full list. In case of a differential
// update it is the version number of the list after the update has been
// applied."
func (r Request) VersionNumber() types.Integer {
	return r.versionNumber
}

// UpdateType returns updateType (section 1.72.1): "This contains the type of
// update (full or differential) of this request."
func (r Request) UpdateType() types.UpdateEnumType {
	return r.updateType
}

// LocalAuthorizationList returns a copy of localAuthorizationList (section
// 1.72.1): "This contains the Local Authorization List entries." It copies the
// list on each call: call it once and keep the result.
func (r Request) LocalAuthorizationList() []types.AuthorizationData {
	return clone.Slice(r.localAuthorizationList)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
