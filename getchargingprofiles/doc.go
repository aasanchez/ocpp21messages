// Package getchargingprofiles implements the OCPP 2.1 GetChargingProfiles
// message (Part 2, Messages, section 1.27): GetChargingProfilesRequest and
// GetChargingProfilesResponse.
//
// GetChargingProfilesRequest (section 1.27.1): "The message
// GetChargingProfilesRequest can be used by the CSMS to request installed
// charging profiles from the Charging Station. The charging profiles will then
// be reported by the Charging Station via ReportChargingProfilesRequest
// messages."
//
// GetChargingProfilesResponse (section 1.27.2): "This contains the field
// definition of the GetChargingProfilesResponse PDU sent by the Charging
// Station to the CSMS in response to a GetChargingProfilesRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getchargingprofiles
