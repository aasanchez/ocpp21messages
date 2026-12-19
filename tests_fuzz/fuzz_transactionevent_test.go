//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/transactionevent"
	types "github.com/aasanchez/ocpp21types"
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
