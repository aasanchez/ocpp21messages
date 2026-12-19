// Package costupdated implements the OCPP 2.1 CostUpdated message (Part 2,
// Messages, section 1.18): CostUpdatedRequest and CostUpdatedResponse.
//
// CostUpdatedRequest (section 1.18.1): "This contains the field definition of
// the CostUpdatedRequest PDU sent by the CSMS to the Charging Station. With
// this request the CSMS can send the current cost of a transaction to a
// Charging Station."
//
// CostUpdatedResponse (section 1.18.2): "This contains the field definition of
// the CostUpdatedResponse PDU sent by the Charging Station to the CSMS in
// response to CostUpdatedRequest. No fields are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package costupdated
