// Package requeststoptransaction implements the OCPP 2.1 RequestStopTransaction
// message (Part 2, Messages, section 1.67): RequestStopTransactionRequest and
// RequestStopTransactionResponse.
//
// RequestStopTransactionRequest (section 1.67.1): "This contains the field
// definitions of the RequestStopTransactionRequest PDU sent to Charging Station
// by CSMS."
//
// RequestStopTransactionResponse (section 1.67.2): "This contains the field
// definitions of the RequestStopTransactionResponse PDU sent from Charging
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
package requeststoptransaction
