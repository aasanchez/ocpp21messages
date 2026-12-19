// Package deletecertificate implements the OCPP 2.1 DeleteCertificate message
// (Part 2, Messages, section 1.21): DeleteCertificateRequest and
// DeleteCertificateResponse.
//
// DeleteCertificateRequest (section 1.21.1): "Used by the CSMS to request
// deletion of an installed certificate on a Charging Station."
//
// DeleteCertificateResponse (section 1.21.2): "Response to a
// DeleteCertificateRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package deletecertificate
