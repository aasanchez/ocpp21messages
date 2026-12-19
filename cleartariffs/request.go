package cleartariffs

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines ClearTariffsRequest.
	requestSection = "Messages 1.15.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
)

// RequestFields holds the fields of a ClearTariffsRequest message (section
// 1.15.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// TariffIds is tariffIds, string[0..60], 0..*. Spec: "Optional. List of
	// tariff Ids to clear. When absent clears all tariffs at evseId."
	TariffIds []types.String60 //nolint:revive // Spec name tariffIds.
	// EvseId is evseId, integer, 0 <= val, 0..1. Spec: "Optional. When present
	// only clear tariffs matching tariffIds at EVSE evseId."
	EvseId *types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ClearTariffsRequest message.
//
// Fields: tariffIds (string[0..60], 0..*), evseId (integer, 0 <= val, 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.15.1
// ClearTariffsRequest.
type Request struct {
	tariffIds  []types.String60 //nolint:revive // Spec name tariffIds.
	evseId     *types.Integer
	customData *types.CustomDataType
}

// NewRequest returns the ClearTariffsRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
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
		tariffIds:  clone.Slice(fields.TariffIds),
		evseId:     clone.Pointer(fields.EvseId),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// TariffIds returns a copy of tariffIds (section 1.15.1): "List of tariff Ids
// to clear. When absent clears all tariffs at evseId." It copies the list on
// each call: call it once and keep the result.
func (r Request) TariffIds() []types.String60 { //nolint:revive // Spec name tariffIds.
	return clone.Slice(r.tariffIds)
}

// EvseId returns a copy of evseId (section 1.15.1), or nil if the field is
// absent: "When present only clear tariffs matching tariffIds at EVSE evseId."
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
