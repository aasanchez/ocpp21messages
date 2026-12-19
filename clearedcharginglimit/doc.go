// Package clearedcharginglimit implements the OCPP 2.1 ClearedChargingLimit
// message (Part 2, Messages, section 1.14): ClearedChargingLimitRequest and
// ClearedChargingLimitResponse.
//
// ClearedChargingLimitRequest (section 1.14.1): "This contains the field
// definition of the ClearedChargingLimitRequest PDU sent by the Charging
// Station to the CSMS."
//
// ClearedChargingLimitResponse (section 1.14.2): "This contains the field
// definition of the ClearedChargingLimitResponse PDU sent by the CSMS to the
// Charging Station. No fields are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package clearedcharginglimit
