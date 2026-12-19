// Package authorize implements the OCPP 2.1 Authorize message (Part 2,
// Messages, section 1.3): AuthorizeRequest and AuthorizeResponse.
//
// AuthorizeRequest (section 1.3.1): "This contains the field definition of the
// AuthorizeRequest PDU sent by the Charging Station to the CSMS."
//
// AuthorizeResponse (section 1.3.2): "This contains the field definition of the
// AuthorizeResponse PDU sent by the CSMS to the Charging Station in response to
// an AuthorizeRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package authorize
