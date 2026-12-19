package setnetworkprofile

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a SetNetworkProfileRequest message (section
// 1.79.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// ConfigurationSlot is configurationSlot, integer, 1..1. Spec: "Required.
	// Slot in which the configuration should be stored."
	ConfigurationSlot types.Integer
	// ConnectionData is connectionData, [types.NetworkConnectionProfileType],
	// 1..1. Spec: "Required. Connection details."
	ConnectionData types.NetworkConnectionProfileType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SetNetworkProfileRequest message. Spec: "With this
// message the CSMS gains the ability to configure the connection data (e.g.
// CSMS URL, OCPP version, APN, etc) on a Charging Station."
//
// Fields: configurationSlot (integer, 1..1), connectionData
// ([types.NetworkConnectionProfileType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.79.1
// SetNetworkProfileRequest.
type Request struct {
	configurationSlot types.Integer
	connectionData    types.NetworkConnectionProfileType
	customData        *types.CustomDataType
}

// NewRequest returns the SetNetworkProfileRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - connectionData: a value built by
//     [types.NewNetworkConnectionProfileType], not the zero value
//     NetworkConnectionProfileType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Class(
			"connectionData",
			fields.ConnectionData,
			types.NewNetworkConnectionProfileType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		configurationSlot: fields.ConfigurationSlot,
		connectionData:    fields.ConnectionData,
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// ConfigurationSlot returns configurationSlot (section 1.79.1): "Slot in which
// the configuration should be stored."
func (r Request) ConfigurationSlot() types.Integer {
	return r.configurationSlot
}

// ConnectionData returns connectionData (section 1.79.1): "Connection details."
func (r Request) ConnectionData() types.NetworkConnectionProfileType {
	return r.connectionData
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
