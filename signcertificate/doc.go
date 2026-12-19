// Package signcertificate implements the OCPP 2.1 SignCertificate message (Part
// 2, Messages, section 1.82): SignCertificateRequest and
// SignCertificateResponse.
//
// SignCertificateRequest (section 1.82.1): "Sent by the Charging Station to the
// CSMS to request that the Certificate Authority signs the public key into a
// certificate."
//
// SignCertificateResponse (section 1.82.2): "Sent by the CSMS to the Charging
// Station in response to the SignCertificateRequest message."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package signcertificate
