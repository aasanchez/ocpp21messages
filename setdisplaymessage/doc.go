// Package setdisplaymessage implements the OCPP 2.1 SetDisplayMessage message
// (Part 2, Messages, section 1.76): SetDisplayMessageRequest and
// SetDisplayMessageResponse.
//
// SetDisplayMessageRequest (section 1.76.1): "This contains the field
// definition of the SetDisplayMessageRequest PDU sent by the CSMS to the
// Charging Station. The CSMS asks the Charging Station to configure a new
// display message that the Charging Station will display (in the future). See
// also O01 - Set Display Message, O02 - Set Display Message for Transaction and
// O06 - Replace Display Message"
//
// SetDisplayMessageResponse (section 1.76.2): "This contains the field
// definition of the SetDisplayMessageResponse PDU sent by the Charging Station
// to the CSMS in a response to a SetDisplayMessageRequest. See also O01 - Set
// Display Message, O02 - Set Display Message for Transaction and O06 - Replace
// Display Message"
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package setdisplaymessage
