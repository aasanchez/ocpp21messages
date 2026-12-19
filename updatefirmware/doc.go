// Package updatefirmware implements the OCPP 2.1 UpdateFirmware message (Part
// 2, Messages, section 1.89): UpdateFirmwareRequest and UpdateFirmwareResponse.
//
// UpdateFirmwareRequest (section 1.89.1): "This contains the field definition
// of the UpdateFirmwareRequest PDU sent by the CSMS to the Charging Station."
//
// UpdateFirmwareResponse (section 1.89.2): "This contains the field definition
// of the UpdateFirmwareResponse PDU sent by the Charging Station to the CSMS in
// response to an UpdateFirmwareRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package updatefirmware
