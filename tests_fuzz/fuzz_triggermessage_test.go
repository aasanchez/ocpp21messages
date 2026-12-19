//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/triggermessage"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzTriggerMessageRequest fuzzes the rules of requestedMessage in
// triggermessage.NewRequest.
func FuzzTriggerMessageRequest(f *testing.F) {
	f.Add(string(types.MessageTriggerEnumTypeBootNotification))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			requestedMessage string,
		) {
			fields := sample.TriggerMessageRequest()

			var failing []string

			requestedMessageItem := types.MessageTriggerEnumType(
				requestedMessage,
			)
			requestedMessageBad := !requestedMessageItem.IsValid()
			fields.RequestedMessage = requestedMessageItem
			failing = failIf(failing, "requestedMessage", requestedMessageBad)

			_, err := triggermessage.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzTriggerMessageResponse fuzzes the rules of status in
// triggermessage.NewResponse.
func FuzzTriggerMessageResponse(f *testing.F) {
	f.Add(string(types.TriggerMessageStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.TriggerMessageResponse()

			var failing []string

			statusItem := types.TriggerMessageStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := triggermessage.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
