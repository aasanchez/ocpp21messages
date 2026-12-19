//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/publishfirmwarestatusnotification"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzPublishFirmwareStatusNotificationRequest fuzzes the rules of status and
// requestId in publishfirmwarestatusnotification.NewRequest.
func FuzzPublishFirmwareStatusNotificationRequest(f *testing.F) {
	const (
		requestIdMin      = 0
		requestIdBelowMin = -1
	)

	f.Add(string(types.PublishFirmwareStatusEnumTypeIdle), requestIdMin)
	f.Add(seedBogus, requestIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
			requestId int,
		) {
			fields := sample.PublishFirmwareStatusNotificationRequest()

			var failing []string

			statusItem := types.PublishFirmwareStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)
			requestIdItem := integerOrSkip(t, requestId)
			requestIdBad := requestId < requestIdMin
			fields.RequestId = &requestIdItem
			failing = failIf(failing, "requestId", requestIdBad)

			_, err := publishfirmwarestatusnotification.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
