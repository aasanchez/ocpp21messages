// Package getcertificatestatus implements the OCPP 2.1 GetCertificateStatus
// message (Part 2, Messages, section 1.26): GetCertificateStatusRequest and
// GetCertificateStatusResponse.
//
// GetCertificateStatusRequest (section 1.26.1): "This contains the field
// definition of the GetCertificateStatusRequest PDU sent by the Charging
// Station to the CSMS."
//
// GetCertificateStatusResponse (section 1.26.2): "This contains the field
// definition of the GetCertificateStatusResponse PDU sent by the CSMS to the
// Charging Station."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getcertificatestatus
