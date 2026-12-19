// Package getinstalledcertificateids implements the OCPP 2.1
// GetInstalledCertificateIds message (Part 2, Messages, section 1.31):
// GetInstalledCertificateIdsRequest and GetInstalledCertificateIdsResponse.
//
// GetInstalledCertificateIdsRequest (section 1.31.1): "Used by the CSMS to
// request an overview of the installed certificates on a Charging Station."
//
// GetInstalledCertificateIdsResponse (section 1.31.2): "Response to a
// GetInstalledCertificateIDsRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getinstalledcertificateids
