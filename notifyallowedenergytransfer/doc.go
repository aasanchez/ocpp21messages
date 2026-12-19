// Package notifyallowedenergytransfer implements the OCPP 2.1
// NotifyAllowedEnergyTransfer message (Part 2, Messages, section 1.44):
// NotifyAllowedEnergyTransferRequest and NotifyAllowedEnergyTransferResponse.
//
// NotifyAllowedEnergyTransferRequest (section 1.44.1): "(2.1) Message sent by
// CSMS to update the list of authorized energy services, e.g. to allow
// bidirectional charging for a charging session that is already in progress.
// One example is that the EV has already started a transaction in charging-only
// mode and meanwhile the CSMS has found that this EV is authorized by some
// secondary actor, such as an aggregating party, to use bidirectional charging.
// This message is then used to give the EV the opportunity to change energy
// service from charging-only to bidirectional charging. Another example is that
// the CSMS wishes to change the active energy service. This is done by updating
// the list of authorized energy services and omitting the currently active
// energy service."
//
// NotifyAllowedEnergyTransferResponse (section 1.44.2): "(2.1) Status of
// NotifyAllowedEnergyServicesRequest. Request should normally not be rejected,
// unless there are some technical problems."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifyallowedenergytransfer
