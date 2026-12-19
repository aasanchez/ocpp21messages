// Package transactionevent implements the OCPP 2.1 TransactionEvent message
// (Part 2, Messages, section 1.84): TransactionEventRequest and
// TransactionEventResponse.
//
// TransactionEventRequest (section 1.84.1): "This section contains the field
// definition of the TransactionEventRequest PDU sent by the Charging Station to
// the CSMS. For each of the eventTypes; Started, Updated and Ended, the
// corresponding cardinality is specified."
//
// TransactionEventResponse (section 1.84.2): "This contains the field
// definition of the TransactionEventResponse PDU sent by the CSMS to the
// Charging Station in response to a TransactionEventRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package transactionevent
