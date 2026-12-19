// Package getlog implements the OCPP 2.1 GetLog message (Part 2, Messages,
// section 1.33): GetLogRequest and GetLogResponse.
//
// GetLogRequest (section 1.33.1): "This contains the field definition of the
// GetLogRequest PDU sent by the CSMS to the Charging Station."
//
// GetLogResponse (section 1.33.2): "This contains the field definition of the
// GetLogResponse PDU sent by the Charging Station to the CSMS in response to a
// GetLogRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getlog
