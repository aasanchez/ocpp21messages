// Package certificatesigned implements the OCPP 2.1 CertificateSigned message
// (Part 2, Messages, section 1.7): CertificateSignedRequest and
// CertificateSignedResponse.
//
// CertificateSignedRequest (section 1.7.1): "This contains the field definition
// of the CertificateSignedRequest PDU sent by the CSMS to the Charging
// Station."
//
// CertificateSignedResponse (section 1.7.2): "This contains the field
// definition of the CertificateSignedResponse PDU sent by the Charging Station
// to the CSMS in response to a CertificateSignedRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package certificatesigned
