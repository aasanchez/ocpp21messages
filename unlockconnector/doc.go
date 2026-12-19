// Package unlockconnector implements the OCPP 2.1 UnlockConnector message (Part
// 2, Messages, section 1.86): UnlockConnectorRequest and
// UnlockConnectorResponse.
//
// UnlockConnectorRequest (section 1.86.1): "This contains the field definition
// of the UnlockConnectorRequest PDU sent by the CSMS to the Charging Station."
//
// UnlockConnectorResponse (section 1.86.2): "This contains the field definition
// of the UnlockConnectorResponse PDU sent by the Charging Station to the CSMS
// in response to an UnlockConnectorRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package unlockconnector
