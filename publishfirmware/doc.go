// Package publishfirmware implements the OCPP 2.1 PublishFirmware message (Part
// 2, Messages, section 1.60): PublishFirmwareRequest and
// PublishFirmwareResponse.
//
// PublishFirmwareRequest (section 1.60.1): "This contains the field definition
// of the PublishFirmwareRequest PDU sent by the CSMS to the Local Controller."
//
// PublishFirmwareResponse (section 1.60.2): "This contains the field definition
// of the PublishFirmwareResponse PDU sent by the Local Controller to the CSMS
// in response to a PublishFirmwareRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package publishfirmware
