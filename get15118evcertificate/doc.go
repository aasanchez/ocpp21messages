// Package get15118evcertificate implements the OCPP 2.1 Get15118EVCertificate
// message (Part 2, Messages, section 1.23): Get15118EVCertificateRequest and
// Get15118EVCertificateResponse.
//
// Get15118EVCertificateRequest (section 1.23.1): "This message is sent by the
// Charging Station to the CSMS if an ISO 15118 vehicle selects the service
// Certificate installation. NOTE: This message is based on
// CertificateInstallationReq Res from ISO 15118 2."
//
// Get15118EVCertificateResponse (section 1.23.2): "Response message from CSMS
// to Charging Station containing the status and optionally new certificate.
// NOTE: This message is based on CertificateInstallationReq Res from ISO
// 15118-2."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package get15118evcertificate
