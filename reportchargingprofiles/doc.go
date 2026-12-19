// Package reportchargingprofiles implements the OCPP 2.1 ReportChargingProfiles
// message (Part 2, Messages, section 1.63): ReportChargingProfilesRequest and
// ReportChargingProfilesResponse.
//
// ReportChargingProfilesRequest (section 1.63.1): "Reports charging profiles
// installed in the Charging Station, as requested via a
// GetChargingProfilesRequest message. The charging profile report can be split
// over multiple ReportChargingProfilesRequest messages, this can be because
// charging profiles for different charging sources need to be reported, or
// because there is just to much data for one message."
//
// ReportChargingProfilesResponse (section 1.63.2): "The
// ReportChargingProfilesResponse message is sent by the CSMS to the Charging
// Station in response to a ReportChargingProfilesRequest. No fields are
// defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package reportchargingprofiles
