// Package batteryswap implements the OCPP 2.1 BatterySwap message (Part 2,
// Messages, section 1.4): BatterySwapRequest and BatterySwapResponse.
//
// BatterySwapRequest (section 1.4.1): "(2.1) Message sent by Charging Station
// when a battery is swapped in or out of a battery swap station."
//
// BatterySwapResponse (section 1.4.2): "(2.1) Empty response by CSMS to confirm
// receipt of BatterySwapRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package batteryswap
