// Package cleardisplaymessage implements the OCPP 2.1 ClearDisplayMessage
// message (Part 2, Messages, section 1.13): ClearDisplayMessageRequest and
// ClearDisplayMessageResponse.
//
// ClearDisplayMessageRequest (section 1.13.1): "This contains the field
// definition of the ClearDisplayMessageRequest PDU sent by the CSMS to the
// Charging Station. The CSMS asks the Charging Station to clear a display
// message that has been configured in the Charging Station to be
// cleared/removed. See also O05 - Clear a Display Message."
//
// ClearDisplayMessageResponse (section 1.13.2): "This contains the field
// definition of the ClearDisplayMessageResponse PDU sent by the Charging
// Station to the CSMS in a response to a ClearDisplayMessageRequest. See also
// O05 - Clear a Display Message."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package cleardisplaymessage
