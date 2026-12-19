// Package setnetworkprofile implements the OCPP 2.1 SetNetworkProfile message
// (Part 2, Messages, section 1.79): SetNetworkProfileRequest and
// SetNetworkProfileResponse.
//
// SetNetworkProfileRequest (section 1.79.1): "With this message the CSMS gains
// the ability to configure the connection data (e.g. CSMS URL, OCPP version,
// APN, etc) on a Charging Station."
//
// SetNetworkProfileResponse (section 1.79.2): "This contains the field
// definition of the SetNetworkProfileResponse PDU sent by the Charging Station
// to the CSMS in response to a SetNetworkProfileRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package setnetworkprofile
