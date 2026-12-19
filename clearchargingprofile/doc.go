// Package clearchargingprofile implements the OCPP 2.1 ClearChargingProfile
// message (Part 2, Messages, section 1.11): ClearChargingProfileRequest and
// ClearChargingProfileResponse.
//
// ClearChargingProfileRequest (section 1.11.1): "This contains the field
// definition of the ClearChargingProfileRequest PDU sent by the CSMS to the
// Charging Station. The CSMS can use this message to clear (remove) either a
// specific charging profile (denoted by id) or a selection of charging profiles
// that match with the values of the optional evse, stackLevel and
// ChargingProfilePurpose fields."
//
// ClearChargingProfileResponse (section 1.11.2): "This contains the field
// definition of the ClearChargingProfileResponse PDU sent by the Charging
// Station to the CSMS in response to a ClearChargingProfileRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package clearchargingprofile
