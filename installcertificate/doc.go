// Package installcertificate implements the OCPP 2.1 InstallCertificate message
// (Part 2, Messages, section 1.41): InstallCertificateRequest and
// InstallCertificateResponse.
//
// InstallCertificateRequest (section 1.41.1): "Used by the CSMS to request
// installation of a certificate on a Charging Station. Note: This message is
// not for installing a TLS client certificate in a charging station. The
// CertificateSignedRequest mechanism is used for that."
//
// InstallCertificateResponse (section 1.41.2): "The response to a
// InstallCertificateRequest, sent by the Charging Station to the CSMS."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package installcertificate
