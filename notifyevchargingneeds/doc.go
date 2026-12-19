// Package notifyevchargingneeds implements the OCPP 2.1 NotifyEVChargingNeeds
// message (Part 2, Messages, section 1.50): NotifyEVChargingNeedsRequest and
// NotifyEVChargingNeedsResponse.
//
// NotifyEVChargingNeedsRequest (section 1.50.1): "The Charging Station uses
// this message to communicate the charging needs as calculated by the EV to the
// CSMS."
//
// NotifyEVChargingNeedsResponse (section 1.50.2): "Response to a
// NotifyEVChargingNeedsRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifyevchargingneeds
