// Package gettransactionstatus implements the OCPP 2.1 GetTransactionStatus
// message (Part 2, Messages, section 1.38): GetTransactionStatusRequest and
// GetTransactionStatusResponse.
//
// GetTransactionStatusRequest (section 1.38.1): "With this message, the CSMS
// can ask the Charging Station whether it has transaction-related messages
// waiting to be delivered to the CSMS. When a transactionId is provided, only
// messages for a specific transaction are asked for."
//
// GetTransactionStatusResponse (section 1.38.2): "The response to a
// GetTransactionStatusRequest, sent by the Charging Station to the CSMS."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package gettransactionstatus
