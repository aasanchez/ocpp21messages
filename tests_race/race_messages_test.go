//go:build race

package race

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/adjustperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/afrrsignal"
	"github.com/aasanchez/ocpp21messages/authorize"
	"github.com/aasanchez/ocpp21messages/batteryswap"
	"github.com/aasanchez/ocpp21messages/bootnotification"
	"github.com/aasanchez/ocpp21messages/cancelreservation"
	"github.com/aasanchez/ocpp21messages/certificatesigned"
	"github.com/aasanchez/ocpp21messages/changeavailability"
	"github.com/aasanchez/ocpp21messages/changetransactiontariff"
	"github.com/aasanchez/ocpp21messages/clearcache"
	"github.com/aasanchez/ocpp21messages/clearchargingprofile"
	"github.com/aasanchez/ocpp21messages/cleardercontrol"
	"github.com/aasanchez/ocpp21messages/cleardisplaymessage"
	"github.com/aasanchez/ocpp21messages/clearedcharginglimit"
	"github.com/aasanchez/ocpp21messages/cleartariffs"
	"github.com/aasanchez/ocpp21messages/clearvariablemonitoring"
	"github.com/aasanchez/ocpp21messages/closeperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/costupdated"
	"github.com/aasanchez/ocpp21messages/customerinformation"
	"github.com/aasanchez/ocpp21messages/datatransfer"
	"github.com/aasanchez/ocpp21messages/deletecertificate"
	"github.com/aasanchez/ocpp21messages/firmwarestatusnotification"
	"github.com/aasanchez/ocpp21messages/get15118evcertificate"
	"github.com/aasanchez/ocpp21messages/getbasereport"
	"github.com/aasanchez/ocpp21messages/getcertificatechainstatus"
	"github.com/aasanchez/ocpp21messages/getcertificatestatus"
	"github.com/aasanchez/ocpp21messages/getchargingprofiles"
	"github.com/aasanchez/ocpp21messages/getcompositeschedule"
	"github.com/aasanchez/ocpp21messages/getdercontrol"
	"github.com/aasanchez/ocpp21messages/getdisplaymessages"
	"github.com/aasanchez/ocpp21messages/getinstalledcertificateids"
	"github.com/aasanchez/ocpp21messages/getlocallistversion"
	"github.com/aasanchez/ocpp21messages/getlog"
	"github.com/aasanchez/ocpp21messages/getmonitoringreport"
	"github.com/aasanchez/ocpp21messages/getperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/getreport"
	"github.com/aasanchez/ocpp21messages/gettariffs"
	"github.com/aasanchez/ocpp21messages/gettransactionstatus"
	"github.com/aasanchez/ocpp21messages/getvariables"
	"github.com/aasanchez/ocpp21messages/heartbeat"
	"github.com/aasanchez/ocpp21messages/installcertificate"
	"github.com/aasanchez/ocpp21messages/internal/testutil"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/logstatusnotification"
	"github.com/aasanchez/ocpp21messages/metervalues"
	"github.com/aasanchez/ocpp21messages/notifyallowedenergytransfer"
	"github.com/aasanchez/ocpp21messages/notifycharginglimit"
	"github.com/aasanchez/ocpp21messages/notifycustomerinformation"
	"github.com/aasanchez/ocpp21messages/notifyderalarm"
	"github.com/aasanchez/ocpp21messages/notifyderstartstop"
	"github.com/aasanchez/ocpp21messages/notifydisplaymessages"
	"github.com/aasanchez/ocpp21messages/notifyevchargingneeds"
	"github.com/aasanchez/ocpp21messages/notifyevchargingschedule"
	"github.com/aasanchez/ocpp21messages/notifyevent"
	"github.com/aasanchez/ocpp21messages/notifymonitoringreport"
	"github.com/aasanchez/ocpp21messages/notifyperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/notifyprioritycharging"
	"github.com/aasanchez/ocpp21messages/notifyreport"
	"github.com/aasanchez/ocpp21messages/notifysettlement"
	"github.com/aasanchez/ocpp21messages/notifywebpaymentstarted"
	"github.com/aasanchez/ocpp21messages/openperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/publishfirmware"
	"github.com/aasanchez/ocpp21messages/publishfirmwarestatusnotification"
	"github.com/aasanchez/ocpp21messages/pulldynamicscheduleupdate"
	"github.com/aasanchez/ocpp21messages/reportchargingprofiles"
	"github.com/aasanchez/ocpp21messages/reportdercontrol"
	"github.com/aasanchez/ocpp21messages/requestbatteryswap"
	"github.com/aasanchez/ocpp21messages/requeststarttransaction"
	"github.com/aasanchez/ocpp21messages/requeststoptransaction"
	"github.com/aasanchez/ocpp21messages/reservationstatusupdate"
	"github.com/aasanchez/ocpp21messages/reservenow"
	"github.com/aasanchez/ocpp21messages/reset"
	"github.com/aasanchez/ocpp21messages/securityeventnotification"
	"github.com/aasanchez/ocpp21messages/sendlocallist"
	"github.com/aasanchez/ocpp21messages/setchargingprofile"
	"github.com/aasanchez/ocpp21messages/setdefaulttariff"
	"github.com/aasanchez/ocpp21messages/setdercontrol"
	"github.com/aasanchez/ocpp21messages/setdisplaymessage"
	"github.com/aasanchez/ocpp21messages/setmonitoringbase"
	"github.com/aasanchez/ocpp21messages/setmonitoringlevel"
	"github.com/aasanchez/ocpp21messages/setnetworkprofile"
	"github.com/aasanchez/ocpp21messages/setvariablemonitoring"
	"github.com/aasanchez/ocpp21messages/setvariables"
	"github.com/aasanchez/ocpp21messages/signcertificate"
	"github.com/aasanchez/ocpp21messages/statusnotification"
	"github.com/aasanchez/ocpp21messages/transactionevent"
	"github.com/aasanchez/ocpp21messages/triggermessage"
	"github.com/aasanchez/ocpp21messages/unlockconnector"
	"github.com/aasanchez/ocpp21messages/unpublishfirmware"
	"github.com/aasanchez/ocpp21messages/updatedynamicschedule"
	"github.com/aasanchez/ocpp21messages/updatefirmware"
	"github.com/aasanchez/ocpp21messages/useprioritycharging"
	"github.com/aasanchez/ocpp21messages/vatnumbervalidation"
)

// TestRace_Messages builds each message part from its sample, then changes
// the fields that the caller passed in (worker 0) while the other workers
// compare the message with a second one built from the same sample. A
// message that shared memory with its fields would fail.
//
//nolint:funlen,maintidx,revive // One entry for each message part.
func TestRace_Messages(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"adjustperiodiceventstream.Request": raceOf(
			sample.AdjustPeriodicEventStreamRequest,
			adjustperiodiceventstream.NewRequest,
		),
		"adjustperiodiceventstream.Response": raceOf(
			sample.AdjustPeriodicEventStreamResponse,
			adjustperiodiceventstream.NewResponse,
		),
		"afrrsignal.Request": raceOf(
			sample.AFRRSignalRequest,
			testutil.NoError(afrrsignal.NewRequest),
		),
		"afrrsignal.Response": raceOf(
			sample.AFRRSignalResponse,
			afrrsignal.NewResponse,
		),
		"authorize.Request": raceOf(
			sample.AuthorizeRequest,
			authorize.NewRequest,
		),
		"authorize.Response": raceOf(
			sample.AuthorizeResponse,
			authorize.NewResponse,
		),
		"batteryswap.Request": raceOf(
			sample.BatterySwapRequest,
			batteryswap.NewRequest,
		),
		"batteryswap.Response": raceOf(
			sample.BatterySwapResponse,
			testutil.NoError(batteryswap.NewResponse),
		),
		"bootnotification.Request": raceOf(
			sample.BootNotificationRequest,
			bootnotification.NewRequest,
		),
		"bootnotification.Response": raceOf(
			sample.BootNotificationResponse,
			bootnotification.NewResponse,
		),
		"cancelreservation.Request": raceOf(
			sample.CancelReservationRequest,
			cancelreservation.NewRequest,
		),
		"cancelreservation.Response": raceOf(
			sample.CancelReservationResponse,
			cancelreservation.NewResponse,
		),
		"certificatesigned.Request": raceOf(
			sample.CertificateSignedRequest,
			certificatesigned.NewRequest,
		),
		"certificatesigned.Response": raceOf(
			sample.CertificateSignedResponse,
			certificatesigned.NewResponse,
		),
		"changeavailability.Request": raceOf(
			sample.ChangeAvailabilityRequest,
			changeavailability.NewRequest,
		),
		"changeavailability.Response": raceOf(
			sample.ChangeAvailabilityResponse,
			changeavailability.NewResponse,
		),
		"changetransactiontariff.Request": raceOf(
			sample.ChangeTransactionTariffRequest,
			testutil.NoError(changetransactiontariff.NewRequest),
		),
		"changetransactiontariff.Response": raceOf(
			sample.ChangeTransactionTariffResponse,
			changetransactiontariff.NewResponse,
		),
		"clearcache.Request": raceOf(
			sample.ClearCacheRequest,
			testutil.NoError(clearcache.NewRequest),
		),
		"clearcache.Response": raceOf(
			sample.ClearCacheResponse,
			clearcache.NewResponse,
		),
		"clearchargingprofile.Request": raceOf(
			sample.ClearChargingProfileRequest,
			testutil.NoError(clearchargingprofile.NewRequest),
		),
		"clearchargingprofile.Response": raceOf(
			sample.ClearChargingProfileResponse,
			clearchargingprofile.NewResponse,
		),
		"cleardercontrol.Request": raceOf(
			sample.ClearDERControlRequest,
			cleardercontrol.NewRequest,
		),
		"cleardercontrol.Response": raceOf(
			sample.ClearDERControlResponse,
			cleardercontrol.NewResponse,
		),
		"cleardisplaymessage.Request": raceOf(
			sample.ClearDisplayMessageRequest,
			cleardisplaymessage.NewRequest,
		),
		"cleardisplaymessage.Response": raceOf(
			sample.ClearDisplayMessageResponse,
			cleardisplaymessage.NewResponse,
		),
		"clearedcharginglimit.Request": raceOf(
			sample.ClearedChargingLimitRequest,
			clearedcharginglimit.NewRequest,
		),
		"clearedcharginglimit.Response": raceOf(
			sample.ClearedChargingLimitResponse,
			testutil.NoError(clearedcharginglimit.NewResponse),
		),
		"cleartariffs.Request": raceOf(
			sample.ClearTariffsRequest,
			cleartariffs.NewRequest,
		),
		"cleartariffs.Response": raceOf(
			sample.ClearTariffsResponse,
			cleartariffs.NewResponse,
		),
		"clearvariablemonitoring.Request": raceOf(
			sample.ClearVariableMonitoringRequest,
			clearvariablemonitoring.NewRequest,
		),
		"clearvariablemonitoring.Response": raceOf(
			sample.ClearVariableMonitoringResponse,
			clearvariablemonitoring.NewResponse,
		),
		"closeperiodiceventstream.Request": raceOf(
			sample.ClosePeriodicEventStreamRequest,
			closeperiodiceventstream.NewRequest,
		),
		"closeperiodiceventstream.Response": raceOf(
			sample.ClosePeriodicEventStreamResponse,
			testutil.NoError(closeperiodiceventstream.NewResponse),
		),
		"costupdated.Request": raceOf(
			sample.CostUpdatedRequest,
			testutil.NoError(costupdated.NewRequest),
		),
		"costupdated.Response": raceOf(
			sample.CostUpdatedResponse,
			testutil.NoError(costupdated.NewResponse),
		),
		"customerinformation.Request": raceOf(
			sample.CustomerInformationRequest,
			customerinformation.NewRequest,
		),
		"customerinformation.Response": raceOf(
			sample.CustomerInformationResponse,
			customerinformation.NewResponse,
		),
		"datatransfer.Request": raceOf(
			sample.DataTransferRequest,
			testutil.NoError(datatransfer.NewRequest),
		),
		"datatransfer.Response": raceOf(
			sample.DataTransferResponse,
			datatransfer.NewResponse,
		),
		"deletecertificate.Request": raceOf(
			sample.DeleteCertificateRequest,
			deletecertificate.NewRequest,
		),
		"deletecertificate.Response": raceOf(
			sample.DeleteCertificateResponse,
			deletecertificate.NewResponse,
		),
		"firmwarestatusnotification.Request": raceOf(
			sample.FirmwareStatusNotificationRequest,
			firmwarestatusnotification.NewRequest,
		),
		"firmwarestatusnotification.Response": raceOf(
			sample.FirmwareStatusNotificationResponse,
			testutil.NoError(firmwarestatusnotification.NewResponse),
		),
		"get15118evcertificate.Request": raceOf(
			sample.Get15118EVCertificateRequest,
			get15118evcertificate.NewRequest,
		),
		"get15118evcertificate.Response": raceOf(
			sample.Get15118EVCertificateResponse,
			get15118evcertificate.NewResponse,
		),
		"getbasereport.Request": raceOf(
			sample.GetBaseReportRequest,
			getbasereport.NewRequest,
		),
		"getbasereport.Response": raceOf(
			sample.GetBaseReportResponse,
			getbasereport.NewResponse,
		),
		"getcertificatechainstatus.Request": raceOf(
			sample.GetCertificateChainStatusRequest,
			getcertificatechainstatus.NewRequest,
		),
		"getcertificatechainstatus.Response": raceOf(
			sample.GetCertificateChainStatusResponse,
			getcertificatechainstatus.NewResponse,
		),
		"getcertificatestatus.Request": raceOf(
			sample.GetCertificateStatusRequest,
			getcertificatestatus.NewRequest,
		),
		"getcertificatestatus.Response": raceOf(
			sample.GetCertificateStatusResponse,
			getcertificatestatus.NewResponse,
		),
		"getchargingprofiles.Request": raceOf(
			sample.GetChargingProfilesRequest,
			getchargingprofiles.NewRequest,
		),
		"getchargingprofiles.Response": raceOf(
			sample.GetChargingProfilesResponse,
			getchargingprofiles.NewResponse,
		),
		"getcompositeschedule.Request": raceOf(
			sample.GetCompositeScheduleRequest,
			getcompositeschedule.NewRequest,
		),
		"getcompositeschedule.Response": raceOf(
			sample.GetCompositeScheduleResponse,
			getcompositeschedule.NewResponse,
		),
		"getdercontrol.Request": raceOf(
			sample.GetDERControlRequest,
			getdercontrol.NewRequest,
		),
		"getdercontrol.Response": raceOf(
			sample.GetDERControlResponse,
			getdercontrol.NewResponse,
		),
		"getdisplaymessages.Request": raceOf(
			sample.GetDisplayMessagesRequest,
			getdisplaymessages.NewRequest,
		),
		"getdisplaymessages.Response": raceOf(
			sample.GetDisplayMessagesResponse,
			getdisplaymessages.NewResponse,
		),
		"getinstalledcertificateids.Request": raceOf(
			sample.GetInstalledCertificateIDsRequest,
			getinstalledcertificateids.NewRequest,
		),
		"getinstalledcertificateids.Response": raceOf(
			sample.GetInstalledCertificateIDsResponse,
			getinstalledcertificateids.NewResponse,
		),
		"getlocallistversion.Request": raceOf(
			sample.GetLocalListVersionRequest,
			testutil.NoError(getlocallistversion.NewRequest),
		),
		"getlocallistversion.Response": raceOf(
			sample.GetLocalListVersionResponse,
			testutil.NoError(getlocallistversion.NewResponse),
		),
		"getlog.Request": raceOf(
			sample.GetLogRequest,
			getlog.NewRequest,
		),
		"getlog.Response": raceOf(
			sample.GetLogResponse,
			getlog.NewResponse,
		),
		"getmonitoringreport.Request": raceOf(
			sample.GetMonitoringReportRequest,
			getmonitoringreport.NewRequest,
		),
		"getmonitoringreport.Response": raceOf(
			sample.GetMonitoringReportResponse,
			getmonitoringreport.NewResponse,
		),
		"getperiodiceventstream.Request": raceOf(
			sample.GetPeriodicEventStreamRequest,
			testutil.NoError(getperiodiceventstream.NewRequest),
		),
		"getperiodiceventstream.Response": raceOf(
			sample.GetPeriodicEventStreamResponse,
			testutil.NoError(getperiodiceventstream.NewResponse),
		),
		"getreport.Request": raceOf(
			sample.GetReportRequest,
			getreport.NewRequest,
		),
		"getreport.Response": raceOf(
			sample.GetReportResponse,
			getreport.NewResponse,
		),
		"gettariffs.Request": raceOf(
			sample.GetTariffsRequest,
			gettariffs.NewRequest,
		),
		"gettariffs.Response": raceOf(
			sample.GetTariffsResponse,
			gettariffs.NewResponse,
		),
		"gettransactionstatus.Request": raceOf(
			sample.GetTransactionStatusRequest,
			testutil.NoError(gettransactionstatus.NewRequest),
		),
		"gettransactionstatus.Response": raceOf(
			sample.GetTransactionStatusResponse,
			testutil.NoError(gettransactionstatus.NewResponse),
		),
		"getvariables.Request": raceOf(
			sample.GetVariablesRequest,
			getvariables.NewRequest,
		),
		"getvariables.Response": raceOf(
			sample.GetVariablesResponse,
			getvariables.NewResponse,
		),
		"heartbeat.Request": raceOf(
			sample.HeartbeatRequest,
			testutil.NoError(heartbeat.NewRequest),
		),
		"heartbeat.Response": raceOf(
			sample.HeartbeatResponse,
			testutil.NoError(heartbeat.NewResponse),
		),
		"installcertificate.Request": raceOf(
			sample.InstallCertificateRequest,
			installcertificate.NewRequest,
		),
		"installcertificate.Response": raceOf(
			sample.InstallCertificateResponse,
			installcertificate.NewResponse,
		),
		"logstatusnotification.Request": raceOf(
			sample.LogStatusNotificationRequest,
			logstatusnotification.NewRequest,
		),
		"logstatusnotification.Response": raceOf(
			sample.LogStatusNotificationResponse,
			testutil.NoError(logstatusnotification.NewResponse),
		),
		"metervalues.Request": raceOf(
			sample.MeterValuesRequest,
			metervalues.NewRequest,
		),
		"metervalues.Response": raceOf(
			sample.MeterValuesResponse,
			testutil.NoError(metervalues.NewResponse),
		),
		"notifyallowedenergytransfer.Request": raceOf(
			sample.NotifyAllowedEnergyTransferRequest,
			notifyallowedenergytransfer.NewRequest,
		),
		"notifyallowedenergytransfer.Response": raceOf(
			sample.NotifyAllowedEnergyTransferResponse,
			notifyallowedenergytransfer.NewResponse,
		),
		"notifycharginglimit.Request": raceOf(
			sample.NotifyChargingLimitRequest,
			notifycharginglimit.NewRequest,
		),
		"notifycharginglimit.Response": raceOf(
			sample.NotifyChargingLimitResponse,
			testutil.NoError(notifycharginglimit.NewResponse),
		),
		"notifycustomerinformation.Request": raceOf(
			sample.NotifyCustomerInformationRequest,
			notifycustomerinformation.NewRequest,
		),
		"notifycustomerinformation.Response": raceOf(
			sample.NotifyCustomerInformationResponse,
			testutil.NoError(notifycustomerinformation.NewResponse),
		),
		"notifyderalarm.Request": raceOf(
			sample.NotifyDERAlarmRequest,
			notifyderalarm.NewRequest,
		),
		"notifyderalarm.Response": raceOf(
			sample.NotifyDERAlarmResponse,
			testutil.NoError(notifyderalarm.NewResponse),
		),
		"notifyderstartstop.Request": raceOf(
			sample.NotifyDERStartStopRequest,
			notifyderstartstop.NewRequest,
		),
		"notifyderstartstop.Response": raceOf(
			sample.NotifyDERStartStopResponse,
			testutil.NoError(notifyderstartstop.NewResponse),
		),
		"notifydisplaymessages.Request": raceOf(
			sample.NotifyDisplayMessagesRequest,
			notifydisplaymessages.NewRequest,
		),
		"notifydisplaymessages.Response": raceOf(
			sample.NotifyDisplayMessagesResponse,
			testutil.NoError(notifydisplaymessages.NewResponse),
		),
		"notifyevchargingneeds.Request": raceOf(
			sample.NotifyEVChargingNeedsRequest,
			notifyevchargingneeds.NewRequest,
		),
		"notifyevchargingneeds.Response": raceOf(
			sample.NotifyEVChargingNeedsResponse,
			notifyevchargingneeds.NewResponse,
		),
		"notifyevchargingschedule.Request": raceOf(
			sample.NotifyEVChargingScheduleRequest,
			notifyevchargingschedule.NewRequest,
		),
		"notifyevchargingschedule.Response": raceOf(
			sample.NotifyEVChargingScheduleResponse,
			notifyevchargingschedule.NewResponse,
		),
		"notifyevent.Request": raceOf(
			sample.NotifyEventRequest,
			notifyevent.NewRequest,
		),
		"notifyevent.Response": raceOf(
			sample.NotifyEventResponse,
			testutil.NoError(notifyevent.NewResponse),
		),
		"notifymonitoringreport.Request": raceOf(
			sample.NotifyMonitoringReportRequest,
			notifymonitoringreport.NewRequest,
		),
		"notifymonitoringreport.Response": raceOf(
			sample.NotifyMonitoringReportResponse,
			testutil.NoError(notifymonitoringreport.NewResponse),
		),
		"notifyperiodiceventstream.Request": raceOf(
			sample.NotifyPeriodicEventStreamRequest,
			notifyperiodiceventstream.NewRequest,
		),
		"notifyprioritycharging.Request": raceOf(
			sample.NotifyPriorityChargingRequest,
			testutil.NoError(notifyprioritycharging.NewRequest),
		),
		"notifyprioritycharging.Response": raceOf(
			sample.NotifyPriorityChargingResponse,
			testutil.NoError(notifyprioritycharging.NewResponse),
		),
		"notifyreport.Request": raceOf(
			sample.NotifyReportRequest,
			notifyreport.NewRequest,
		),
		"notifyreport.Response": raceOf(
			sample.NotifyReportResponse,
			testutil.NoError(notifyreport.NewResponse),
		),
		"notifysettlement.Request": raceOf(
			sample.NotifySettlementRequest,
			notifysettlement.NewRequest,
		),
		"notifysettlement.Response": raceOf(
			sample.NotifySettlementResponse,
			testutil.NoError(notifysettlement.NewResponse),
		),
		"notifywebpaymentstarted.Request": raceOf(
			sample.NotifyWebPaymentStartedRequest,
			notifywebpaymentstarted.NewRequest,
		),
		"notifywebpaymentstarted.Response": raceOf(
			sample.NotifyWebPaymentStartedResponse,
			testutil.NoError(notifywebpaymentstarted.NewResponse),
		),
		"openperiodiceventstream.Request": raceOf(
			sample.OpenPeriodicEventStreamRequest,
			testutil.NoError(openperiodiceventstream.NewRequest),
		),
		"openperiodiceventstream.Response": raceOf(
			sample.OpenPeriodicEventStreamResponse,
			openperiodiceventstream.NewResponse,
		),
		"publishfirmware.Request": raceOf(
			sample.PublishFirmwareRequest,
			publishfirmware.NewRequest,
		),
		"publishfirmware.Response": raceOf(
			sample.PublishFirmwareResponse,
			publishfirmware.NewResponse,
		),
		"publishfirmwarestatusnotification.Request": raceOf(
			sample.PublishFirmwareStatusNotificationRequest,
			publishfirmwarestatusnotification.NewRequest,
		),
		"publishfirmwarestatusnotification.Response": raceOf(
			sample.PublishFirmwareStatusNotificationResponse,
			testutil.NoError(publishfirmwarestatusnotification.NewResponse),
		),
		"pulldynamicscheduleupdate.Request": raceOf(
			sample.PullDynamicScheduleUpdateRequest,
			testutil.NoError(pulldynamicscheduleupdate.NewRequest),
		),
		"pulldynamicscheduleupdate.Response": raceOf(
			sample.PullDynamicScheduleUpdateResponse,
			pulldynamicscheduleupdate.NewResponse,
		),
		"reportchargingprofiles.Request": raceOf(
			sample.ReportChargingProfilesRequest,
			reportchargingprofiles.NewRequest,
		),
		"reportchargingprofiles.Response": raceOf(
			sample.ReportChargingProfilesResponse,
			testutil.NoError(reportchargingprofiles.NewResponse),
		),
		"reportdercontrol.Request": raceOf(
			sample.ReportDERControlRequest,
			reportdercontrol.NewRequest,
		),
		"reportdercontrol.Response": raceOf(
			sample.ReportDERControlResponse,
			testutil.NoError(reportdercontrol.NewResponse),
		),
		"requestbatteryswap.Request": raceOf(
			sample.RequestBatterySwapRequest,
			testutil.NoError(requestbatteryswap.NewRequest),
		),
		"requestbatteryswap.Response": raceOf(
			sample.RequestBatterySwapResponse,
			requestbatteryswap.NewResponse,
		),
		"requeststarttransaction.Request": raceOf(
			sample.RequestStartTransactionRequest,
			requeststarttransaction.NewRequest,
		),
		"requeststarttransaction.Response": raceOf(
			sample.RequestStartTransactionResponse,
			requeststarttransaction.NewResponse,
		),
		"requeststoptransaction.Request": raceOf(
			sample.RequestStopTransactionRequest,
			testutil.NoError(requeststoptransaction.NewRequest),
		),
		"requeststoptransaction.Response": raceOf(
			sample.RequestStopTransactionResponse,
			requeststoptransaction.NewResponse,
		),
		"reservationstatusupdate.Request": raceOf(
			sample.ReservationStatusUpdateRequest,
			reservationstatusupdate.NewRequest,
		),
		"reservationstatusupdate.Response": raceOf(
			sample.ReservationStatusUpdateResponse,
			testutil.NoError(reservationstatusupdate.NewResponse),
		),
		"reservenow.Request": raceOf(
			sample.ReserveNowRequest,
			reservenow.NewRequest,
		),
		"reservenow.Response": raceOf(
			sample.ReserveNowResponse,
			reservenow.NewResponse,
		),
		"reset.Request": raceOf(
			sample.ResetRequest,
			reset.NewRequest,
		),
		"reset.Response": raceOf(
			sample.ResetResponse,
			reset.NewResponse,
		),
		"securityeventnotification.Request": raceOf(
			sample.SecurityEventNotificationRequest,
			testutil.NoError(securityeventnotification.NewRequest),
		),
		"securityeventnotification.Response": raceOf(
			sample.SecurityEventNotificationResponse,
			testutil.NoError(securityeventnotification.NewResponse),
		),
		"sendlocallist.Request": raceOf(
			sample.SendLocalListRequest,
			sendlocallist.NewRequest,
		),
		"sendlocallist.Response": raceOf(
			sample.SendLocalListResponse,
			sendlocallist.NewResponse,
		),
		"setchargingprofile.Request": raceOf(
			sample.SetChargingProfileRequest,
			setchargingprofile.NewRequest,
		),
		"setchargingprofile.Response": raceOf(
			sample.SetChargingProfileResponse,
			setchargingprofile.NewResponse,
		),
		"setdefaulttariff.Request": raceOf(
			sample.SetDefaultTariffRequest,
			setdefaulttariff.NewRequest,
		),
		"setdefaulttariff.Response": raceOf(
			sample.SetDefaultTariffResponse,
			setdefaulttariff.NewResponse,
		),
		"setdercontrol.Request": raceOf(
			sample.SetDERControlRequest,
			setdercontrol.NewRequest,
		),
		"setdercontrol.Response": raceOf(
			sample.SetDERControlResponse,
			setdercontrol.NewResponse,
		),
		"setdisplaymessage.Request": raceOf(
			sample.SetDisplayMessageRequest,
			setdisplaymessage.NewRequest,
		),
		"setdisplaymessage.Response": raceOf(
			sample.SetDisplayMessageResponse,
			setdisplaymessage.NewResponse,
		),
		"setmonitoringbase.Request": raceOf(
			sample.SetMonitoringBaseRequest,
			setmonitoringbase.NewRequest,
		),
		"setmonitoringbase.Response": raceOf(
			sample.SetMonitoringBaseResponse,
			setmonitoringbase.NewResponse,
		),
		"setmonitoringlevel.Request": raceOf(
			sample.SetMonitoringLevelRequest,
			setmonitoringlevel.NewRequest,
		),
		"setmonitoringlevel.Response": raceOf(
			sample.SetMonitoringLevelResponse,
			setmonitoringlevel.NewResponse,
		),
		"setnetworkprofile.Request": raceOf(
			sample.SetNetworkProfileRequest,
			setnetworkprofile.NewRequest,
		),
		"setnetworkprofile.Response": raceOf(
			sample.SetNetworkProfileResponse,
			setnetworkprofile.NewResponse,
		),
		"setvariablemonitoring.Request": raceOf(
			sample.SetVariableMonitoringRequest,
			setvariablemonitoring.NewRequest,
		),
		"setvariablemonitoring.Response": raceOf(
			sample.SetVariableMonitoringResponse,
			setvariablemonitoring.NewResponse,
		),
		"setvariables.Request": raceOf(
			sample.SetVariablesRequest,
			setvariables.NewRequest,
		),
		"setvariables.Response": raceOf(
			sample.SetVariablesResponse,
			setvariables.NewResponse,
		),
		"signcertificate.Request": raceOf(
			sample.SignCertificateRequest,
			signcertificate.NewRequest,
		),
		"signcertificate.Response": raceOf(
			sample.SignCertificateResponse,
			signcertificate.NewResponse,
		),
		"statusnotification.Request": raceOf(
			sample.StatusNotificationRequest,
			statusnotification.NewRequest,
		),
		"statusnotification.Response": raceOf(
			sample.StatusNotificationResponse,
			testutil.NoError(statusnotification.NewResponse),
		),
		"transactionevent.Request": raceOf(
			sample.TransactionEventRequest,
			transactionevent.NewRequest,
		),
		"transactionevent.Response": raceOf(
			sample.TransactionEventResponse,
			transactionevent.NewResponse,
		),
		"triggermessage.Request": raceOf(
			sample.TriggerMessageRequest,
			triggermessage.NewRequest,
		),
		"triggermessage.Response": raceOf(
			sample.TriggerMessageResponse,
			triggermessage.NewResponse,
		),
		"unlockconnector.Request": raceOf(
			sample.UnlockConnectorRequest,
			unlockconnector.NewRequest,
		),
		"unlockconnector.Response": raceOf(
			sample.UnlockConnectorResponse,
			unlockconnector.NewResponse,
		),
		"unpublishfirmware.Request": raceOf(
			sample.UnpublishFirmwareRequest,
			testutil.NoError(unpublishfirmware.NewRequest),
		),
		"unpublishfirmware.Response": raceOf(
			sample.UnpublishFirmwareResponse,
			unpublishfirmware.NewResponse,
		),
		"updatedynamicschedule.Request": raceOf(
			sample.UpdateDynamicScheduleRequest,
			testutil.NoError(updatedynamicschedule.NewRequest),
		),
		"updatedynamicschedule.Response": raceOf(
			sample.UpdateDynamicScheduleResponse,
			updatedynamicschedule.NewResponse,
		),
		"updatefirmware.Request": raceOf(
			sample.UpdateFirmwareRequest,
			updatefirmware.NewRequest,
		),
		"updatefirmware.Response": raceOf(
			sample.UpdateFirmwareResponse,
			updatefirmware.NewResponse,
		),
		"useprioritycharging.Request": raceOf(
			sample.UsePriorityChargingRequest,
			testutil.NoError(useprioritycharging.NewRequest),
		),
		"useprioritycharging.Response": raceOf(
			sample.UsePriorityChargingResponse,
			useprioritycharging.NewResponse,
		),
		"vatnumbervalidation.Request": raceOf(
			sample.VatNumberValidationRequest,
			vatnumbervalidation.NewRequest,
		),
		"vatnumbervalidation.Response": raceOf(
			sample.VatNumberValidationResponse,
			vatnumbervalidation.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
