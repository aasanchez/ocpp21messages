// Package getlocallistversion implements the OCPP 2.1 GetLocalListVersion
// message (Part 2, Messages, section 1.32): GetLocalListVersionRequest and
// GetLocalListVersionResponse.
//
// GetLocalListVersionRequest (section 1.32.1): "This contains the field
// definition of the GetLocalListVersionRequest PDU sent by the CSMS to the
// Charging Station. No fields are defined."
//
// GetLocalListVersionResponse (section 1.32.2): "This contains the field
// definition of the GetLocalListVersionResponse PDU sent by the Charging
// Station to CSMS in response to a GetLocalListVersionRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getlocallistversion
