// Package notifycharginglimit implements the OCPP 2.1 NotifyChargingLimit
// message (Part 2, Messages, section 1.45): NotifyChargingLimitRequest and
// NotifyChargingLimitResponse.
//
// NotifyChargingLimitRequest (section 1.45.1): "The message
// NotifyChargingLimitRequest can be used to communicate a charging limit, set
// by an external system on the Charging Station (Not installed by the CSO via
// SetChargingProfileRequest), to the CSMS."
//
// NotifyChargingLimitResponse (section 1.45.2): "The
// NotifyChargingLimitResponse message is sent by the CSMS to the Charging
// Station in response to a NotifyChargingLimitsRequest. No fields are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifycharginglimit
