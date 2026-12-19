package statusnotification

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// StatusNotificationRequest.
	requestSection = "Messages 1.83.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
	// requestConnectorIdMin is the smallest value of connectorId (integer, 0 <=
	// val).
	requestConnectorIdMin = 0
	// requestConnectorStatusRule is the description of connectorStatus in
	// section 1.83.1.
	requestConnectorStatusRule = "Required. This contains the current status " +
		"of the Connector."
)

// RequestFields holds the fields of a StatusNotificationRequest message
// (section 1.83.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. The time for
	// which the status is reported."
	Timestamp types.DateTime
	// ConnectorStatus is connectorStatus, [types.ConnectorStatusEnumType],
	// 1..1. Spec: "Required. This contains the current status of the
	// Connector."
	ConnectorStatus types.ConnectorStatusEnumType
	// EvseId is evseId, integer, 0 <= val, 1..1. Spec: "Required. The id of the
	// EVSE to which the connector belongs for which the the status is
	// reported."
	EvseId types.Integer
	// ConnectorId is connectorId, integer, 0 <= val, 1..1. Spec: "Required. The
	// id of the connector within the EVSE for which the status is reported."
	ConnectorId types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 StatusNotificationRequest message. Spec: "This
// contains the field definition of the StatusNotificationRequest PDU sent by
// the Charging Station to the CSMS. This message might be removed in a future
// version of OCPP. It will be replaced by Device Management Monitoring events."
//
// Fields: timestamp (dateTime, 1..1), connectorStatus
// ([types.ConnectorStatusEnumType], 1..1), evseId (integer, 0 <= val, 1..1),
// connectorId (integer, 0 <= val, 1..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.83.1
// StatusNotificationRequest.
type Request struct {
	timestamp       types.DateTime
	connectorStatus types.ConnectorStatusEnumType
	evseId          types.Integer
	connectorId     types.Integer
	customData      *types.CustomDataType
}

// NewRequest returns the StatusNotificationRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - connectorStatus: required, and a value of
//     [types.ConnectorStatusEnumType] (section 3.24). The empty string wraps
//     [types.ErrEmptyValue].
//   - evseId: integer, 0 <= val.
//   - connectorId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"connectorStatus",
			"ConnectorStatusEnumType",
			fields.ConnectorStatus,
			requestConnectorStatusRule,
			requestSection,
			"Enumerations 3.24",
		),
		check.Integer(
			"evseId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
		check.Integer(
			"connectorId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.ConnectorId,
			requestConnectorIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		timestamp:       fields.Timestamp,
		connectorStatus: fields.ConnectorStatus,
		evseId:          fields.EvseId,
		connectorId:     fields.ConnectorId,
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// Timestamp returns timestamp (section 1.83.1): "The time for which the status
// is reported."
func (r Request) Timestamp() types.DateTime {
	return r.timestamp
}

// ConnectorStatus returns connectorStatus (section 1.83.1): "This contains the
// current status of the Connector."
func (r Request) ConnectorStatus() types.ConnectorStatusEnumType {
	return r.connectorStatus
}

// EvseId returns evseId (section 1.83.1): "The id of the EVSE to which the
// connector belongs for which the the status is reported."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// ConnectorId returns connectorId (section 1.83.1): "The id of the connector
// within the EVSE for which the status is reported."
func (r Request) ConnectorId() types.Integer {
	return r.connectorId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
