//go:build !functional && !integration

package transactionevent_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzTransactionEventRequest fuzzes the rules of eventType, triggerReason,
// seqNo, numberOfPhasesUsed, reservationId and preconditioningStatus in
// transactionevent.NewRequest.
//
//nolint:funlen,revive // One block for each rule of the message.
func FuzzTransactionEventRequest(f *testing.F) {
	const (
		seqNoMin              = 0
		seqNoBelowMin         = -1
		phasesUsedMin         = 0
		phasesUsedBelowMin    = -1
		phasesUsedMax         = 3
		reservationIdMin      = 0
		reservationIdBelowMin = -1
	)

	f.Add(
		string(types.TransactionEventEnumTypeEnded),
		string(types.TriggerReasonEnumTypeAbnormalCondition),
		seqNoMin,
		phasesUsedMin,
		reservationIdMin,
		string(types.PreconditioningStatusEnumTypeUnknown),
	)
	f.Add(
		seedBogus,
		seedBogus,
		seqNoBelowMin,
		phasesUsedBelowMin,
		reservationIdBelowMin,
		seedBogus,
	)

	f.Fuzz(
		func(
			t *testing.T,
			eventType string,
			triggerReason string,
			seqNo int,
			phasesUsed int,
			reservationId int,
			preconditioningStatus string,
		) {
			fields := sample.TransactionEventRequest()

			var failing []string

			eventTypeItem := types.TransactionEventEnumType(eventType)
			eventTypeBad := !eventTypeItem.IsValid()
			fields.EventType = eventTypeItem
			failing = failIf(failing, "eventType", eventTypeBad)
			triggerReasonItem := types.TriggerReasonEnumType(triggerReason)
			triggerReasonBad := !triggerReasonItem.IsValid()
			fields.TriggerReason = triggerReasonItem
			failing = failIf(failing, "triggerReason", triggerReasonBad)
			seqNoItem := integerOrSkip(t, seqNo)
			seqNoBad := seqNo < seqNoMin
			fields.SeqNo = seqNoItem
			failing = failIf(failing, "seqNo", seqNoBad)
			phasesUsedItem := integerOrSkip(t, phasesUsed)
			phasesUsedBad := phasesUsed < phasesUsedMin ||
				phasesUsed > phasesUsedMax
			fields.NumberOfPhasesUsed = &phasesUsedItem
			failing = failIf(failing, "numberOfPhasesUsed", phasesUsedBad)
			reservationIdItem := integerOrSkip(t, reservationId)
			reservationIdBad := reservationId < reservationIdMin
			fields.ReservationId = &reservationIdItem
			failing = failIf(failing, "reservationId", reservationIdBad)
			preconditioningStatusItem := types.PreconditioningStatusEnumType(
				preconditioningStatus,
			)
			preconditioningStatusBad := !preconditioningStatusItem.IsValid()
			fields.PreconditioningStatus = &preconditioningStatusItem
			failing = failIf(
				failing,
				"preconditioningStatus",
				preconditioningStatusBad,
			)

			_, err := transactionevent.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzTransactionEventResponse fuzzes the rules of chargingPriority and
// updatedPersonalMessageExtra in transactionevent.NewResponse.
func FuzzTransactionEventResponse(f *testing.F) {
	const (
		priorityMin          = -9
		priorityMax          = 9
		priorityAboveMax     = 10
		messageExtraTooMany  = 5
		messageExtraMaxItems = 4
	)

	f.Add(priorityMin, uint8(seedOneItem))
	f.Add(priorityAboveMax, uint8(messageExtraTooMany))

	f.Fuzz(
		func(
			t *testing.T,
			priority int,
			messageExtraCount uint8,
		) {
			fields := sample.TransactionEventResponse()

			var failing []string

			fields.ChargingPriority = new(integerOrSkip(t, priority))
			failing = failIf(
				failing,
				"chargingPriority",
				priority < priorityMin || priority > priorityMax,
			)

			fields.UpdatedPersonalMessageExtra = slices.Repeat(
				[]types.MessageContentType{
					fields.UpdatedPersonalMessageExtra[firstItem],
				},
				int(messageExtraCount),
			)
			failing = failIf(
				failing,
				"updatedPersonalMessageExtra",
				int(messageExtraCount) > messageExtraMaxItems,
			)

			_, err := transactionevent.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}

const (
	// seedBogus is not a value of any enumeration.
	seedBogus = "Bogus"
	// seedOneItem is a list with one item.
	seedOneItem = 1
	// firstItem is the index of the first item of a list.
	firstItem = 0
)

// integerOrSkip returns the Integer for value, or skips the input when
// value is outside the range of the OCPP integer type.
func integerOrSkip(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip()
	}

	return integer
}

// failIf returns failing with field added when broken is true.
//
//nolint:revive // broken is the result of a rule, not a mode.
func failIf(failing []string, field string, broken bool) []string {
	if broken && !slices.Contains(failing, field) {
		return append(failing, field)
	}

	return failing
}

// requireFailing fails the test unless err is nil when failing is nil,
// and otherwise holds a [*types.ValidationError] for each field of failing
// and none for another field.
func requireFailing(t *testing.T, err error, failing []string) {
	t.Helper()

	if failing == nil {
		if err != nil {
			t.Fatalf("error = %v, want nil", err)
		}

		return
	}

	seen := failingSeen(t, err, failing)

	for _, field := range failing {
		if !seen[field] {
			t.Fatalf("error = %v, want an error for %q", err, field)
		}
	}
}

// failingSeen returns the fields of failing that err has an error for,
// and fails the test for an error of another field.
func failingSeen(t *testing.T, err error, failing []string) map[string]bool {
	t.Helper()

	seen := map[string]bool{}

	for _, validationErr := range types.ValidationErrors(err) {
		field := owner(validationErr.Field, failing)
		if field == "" {
			t.Fatalf("Field = %q, want one of %q", validationErr.Field, failing)
		}

		seen[field] = true
	}

	return seen
}

// owner returns the field of failing that path is, or is inside, and ""
// when there is none.
func owner(path string, failing []string) string {
	for _, field := range failing {
		if path == field ||
			strings.HasPrefix(path, field+".") ||
			strings.HasPrefix(path, field+"[") {
			return field
		}
	}

	return ""
}
