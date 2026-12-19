// Package requeststarttransaction implements the OCPP 2.1
// RequestStartTransaction message (Part 2, Messages, section 1.66):
// RequestStartTransactionRequest and RequestStartTransactionResponse.
//
// RequestStartTransactionRequest (section 1.66.1): "This contains the field
// definitions of the RequestStartTransactionRequest PDU sent to Charging
// Station by CSMS."
//
// RequestStartTransactionResponse (section 1.66.2): "This contains the field
// definitions of the RequestStartTransactionResponse PDU sent from Charging
// Station to CSMS."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package requeststarttransaction
