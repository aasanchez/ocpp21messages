// Package datatransfer implements the OCPP 2.1 DataTransfer message (Part 2,
// Messages, section 1.20): DataTransferRequest and DataTransferResponse.
//
// DataTransferRequest (section 1.20.1): "This contains the field definition of
// the DataTransferRequest PDU sent either by the CSMS to the Charging Station
// or vice versa."
//
// DataTransferResponse (section 1.20.2): "This contains the field definition of
// the DataTransferResponse PDU sent by the Charging Station to the CSMS or vice
// versa in response to a DataTransferRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package datatransfer
