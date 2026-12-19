//go:build bench

package benchmark

import (
	"maps"
	"slices"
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

// BenchmarkNew measures the constructor of each message part, with every
// field set: the rules it checks and the copies it makes.
//
//nolint:funlen,maintidx,revive // One entry for each message part.
func BenchmarkNew(b *testing.B) {
	benchmarks := map[string]func(*testing.B){
		"adjustperiodiceventstream.Request": benchOf(
			sample.AdjustPeriodicEventStreamRequest,
			adjustperiodiceventstream.NewRequest,
		),
		"adjustperiodiceventstream.Response": benchOf(
			sample.AdjustPeriodicEventStreamResponse,
			adjustperiodiceventstream.NewResponse,
		),
		"afrrsignal.Request": benchOf(
			sample.AFRRSignalRequest,
			testutil.NoError(afrrsignal.NewRequest),
		),
		"afrrsignal.Response": benchOf(
			sample.AFRRSignalResponse,
			afrrsignal.NewResponse,
		),
		"authorize.Request": benchOf(
			sample.AuthorizeRequest,
			authorize.NewRequest,
		),
		"authorize.Response": benchOf(
			sample.AuthorizeResponse,
			authorize.NewResponse,
		),
		"batteryswap.Request": benchOf(
			sample.BatterySwapRequest,
			batteryswap.NewRequest,
		),
		"batteryswap.Response": benchOf(
			sample.BatterySwapResponse,
			testutil.NoError(batteryswap.NewResponse),
		),
		"bootnotification.Request": benchOf(
			sample.BootNotificationRequest,
			bootnotification.NewRequest,
		),
		"bootnotification.Response": benchOf(
			sample.BootNotificationResponse,
			bootnotification.NewResponse,
		),
		"cancelreservation.Request": benchOf(
			sample.CancelReservationRequest,
			cancelreservation.NewRequest,
		),
		"cancelreservation.Response": benchOf(
			sample.CancelReservationResponse,
			cancelreservation.NewResponse,
		),
		"certificatesigned.Request": benchOf(
			sample.CertificateSignedRequest,
			certificatesigned.NewRequest,
		),
		"certificatesigned.Response": benchOf(
			sample.CertificateSignedResponse,
			certificatesigned.NewResponse,
		),
		"changeavailability.Request": benchOf(
			sample.ChangeAvailabilityRequest,
			changeavailability.NewRequest,
		),
		"changeavailability.Response": benchOf(
			sample.ChangeAvailabilityResponse,
			changeavailability.NewResponse,
		),
		"changetransactiontariff.Request": benchOf(
			sample.ChangeTransactionTariffRequest,
			testutil.NoError(changetransactiontariff.NewRequest),
		),
		"changetransactiontariff.Response": benchOf(
			sample.ChangeTransactionTariffResponse,
			changetransactiontariff.NewResponse,
		),
		"clearcache.Request": benchOf(
			sample.ClearCacheRequest,
			testutil.NoError(clearcache.NewRequest),
		),
		"clearcache.Response": benchOf(
			sample.ClearCacheResponse,
			clearcache.NewResponse,
		),
		"clearchargingprofile.Request": benchOf(
			sample.ClearChargingProfileRequest,
			testutil.NoError(clearchargingprofile.NewRequest),
		),
		"clearchargingprofile.Response": benchOf(
			sample.ClearChargingProfileResponse,
			clearchargingprofile.NewResponse,
		),
		"cleardercontrol.Request": benchOf(
			sample.ClearDERControlRequest,
			cleardercontrol.NewRequest,
		),
		"cleardercontrol.Response": benchOf(
			sample.ClearDERControlResponse,
			cleardercontrol.NewResponse,
		),
		"cleardisplaymessage.Request": benchOf(
			sample.ClearDisplayMessageRequest,
			cleardisplaymessage.NewRequest,
		),
		"cleardisplaymessage.Response": benchOf(
			sample.ClearDisplayMessageResponse,
			cleardisplaymessage.NewResponse,
		),
		"clearedcharginglimit.Request": benchOf(
			sample.ClearedChargingLimitRequest,
			clearedcharginglimit.NewRequest,
		),
		"clearedcharginglimit.Response": benchOf(
			sample.ClearedChargingLimitResponse,
			testutil.NoError(clearedcharginglimit.NewResponse),
		),
		"cleartariffs.Request": benchOf(
			sample.ClearTariffsRequest,
			cleartariffs.NewRequest,
		),
		"cleartariffs.Response": benchOf(
			sample.ClearTariffsResponse,
			cleartariffs.NewResponse,
		),
		"clearvariablemonitoring.Request": benchOf(
			sample.ClearVariableMonitoringRequest,
			clearvariablemonitoring.NewRequest,
		),
		"clearvariablemonitoring.Response": benchOf(
			sample.ClearVariableMonitoringResponse,
			clearvariablemonitoring.NewResponse,
		),
		"closeperiodiceventstream.Request": benchOf(
			sample.ClosePeriodicEventStreamRequest,
			closeperiodiceventstream.NewRequest,
		),
		"closeperiodiceventstream.Response": benchOf(
			sample.ClosePeriodicEventStreamResponse,
			testutil.NoError(closeperiodiceventstream.NewResponse),
		),
		"costupdated.Request": benchOf(
			sample.CostUpdatedRequest,
			testutil.NoError(costupdated.NewRequest),
		),
		"costupdated.Response": benchOf(
			sample.CostUpdatedResponse,
			testutil.NoError(costupdated.NewResponse),
		),
		"customerinformation.Request": benchOf(
			sample.CustomerInformationRequest,
			customerinformation.NewRequest,
		),
		"customerinformation.Response": benchOf(
			sample.CustomerInformationResponse,
			customerinformation.NewResponse,
		),
		"datatransfer.Request": benchOf(
			sample.DataTransferRequest,
			testutil.NoError(datatransfer.NewRequest),
		),
		"datatransfer.Response": benchOf(
			sample.DataTransferResponse,
			datatransfer.NewResponse,
		),
		"deletecertificate.Request": benchOf(
			sample.DeleteCertificateRequest,
			deletecertificate.NewRequest,
		),
		"deletecertificate.Response": benchOf(
			sample.DeleteCertificateResponse,
			deletecertificate.NewResponse,
		),
		"firmwarestatusnotification.Request": benchOf(
			sample.FirmwareStatusNotificationRequest,
			firmwarestatusnotification.NewRequest,
		),
		"firmwarestatusnotification.Response": benchOf(
			sample.FirmwareStatusNotificationResponse,
			testutil.NoError(firmwarestatusnotification.NewResponse),
		),
		"get15118evcertificate.Request": benchOf(
			sample.Get15118EVCertificateRequest,
			get15118evcertificate.NewRequest,
		),
		"get15118evcertificate.Response": benchOf(
			sample.Get15118EVCertificateResponse,
			get15118evcertificate.NewResponse,
		),
		"getbasereport.Request": benchOf(
			sample.GetBaseReportRequest,
			getbasereport.NewRequest,
		),
		"getbasereport.Response": benchOf(
			sample.GetBaseReportResponse,
			getbasereport.NewResponse,
		),
		"getcertificatechainstatus.Request": benchOf(
			sample.GetCertificateChainStatusRequest,
			getcertificatechainstatus.NewRequest,
		),
		"getcertificatechainstatus.Response": benchOf(
			sample.GetCertificateChainStatusResponse,
			getcertificatechainstatus.NewResponse,
		),
		"getcertificatestatus.Request": benchOf(
			sample.GetCertificateStatusRequest,
			getcertificatestatus.NewRequest,
		),
		"getcertificatestatus.Response": benchOf(
			sample.GetCertificateStatusResponse,
			getcertificatestatus.NewResponse,
		),
		"getchargingprofiles.Request": benchOf(
			sample.GetChargingProfilesRequest,
			getchargingprofiles.NewRequest,
		),
		"getchargingprofiles.Response": benchOf(
			sample.GetChargingProfilesResponse,
			getchargingprofiles.NewResponse,
		),
		"getcompositeschedule.Request": benchOf(
			sample.GetCompositeScheduleRequest,
			getcompositeschedule.NewRequest,
		),
		"getcompositeschedule.Response": benchOf(
			sample.GetCompositeScheduleResponse,
			getcompositeschedule.NewResponse,
		),
		"getdercontrol.Request": benchOf(
			sample.GetDERControlRequest,
			getdercontrol.NewRequest,
		),
		"getdercontrol.Response": benchOf(
			sample.GetDERControlResponse,
			getdercontrol.NewResponse,
		),
		"getdisplaymessages.Request": benchOf(
			sample.GetDisplayMessagesRequest,
			getdisplaymessages.NewRequest,
		),
		"getdisplaymessages.Response": benchOf(
			sample.GetDisplayMessagesResponse,
			getdisplaymessages.NewResponse,
		),
		"getinstalledcertificateids.Request": benchOf(
			sample.GetInstalledCertificateIDsRequest,
			getinstalledcertificateids.NewRequest,
		),
		"getinstalledcertificateids.Response": benchOf(
			sample.GetInstalledCertificateIDsResponse,
			getinstalledcertificateids.NewResponse,
		),
		"getlocallistversion.Request": benchOf(
			sample.GetLocalListVersionRequest,
			testutil.NoError(getlocallistversion.NewRequest),
		),
		"getlocallistversion.Response": benchOf(
			sample.GetLocalListVersionResponse,
			testutil.NoError(getlocallistversion.NewResponse),
		),
		"getlog.Request": benchOf(
			sample.GetLogRequest,
			getlog.NewRequest,
		),
		"getlog.Response": benchOf(
			sample.GetLogResponse,
			getlog.NewResponse,
		),
		"getmonitoringreport.Request": benchOf(
			sample.GetMonitoringReportRequest,
			getmonitoringreport.NewRequest,
		),
		"getmonitoringreport.Response": benchOf(
			sample.GetMonitoringReportResponse,
			getmonitoringreport.NewResponse,
		),
		"getperiodiceventstream.Request": benchOf(
			sample.GetPeriodicEventStreamRequest,
			testutil.NoError(getperiodiceventstream.NewRequest),
		),
		"getperiodiceventstream.Response": benchOf(
			sample.GetPeriodicEventStreamResponse,
			testutil.NoError(getperiodiceventstream.NewResponse),
		),
		"getreport.Request": benchOf(
			sample.GetReportRequest,
			getreport.NewRequest,
		),
		"getreport.Response": benchOf(
			sample.GetReportResponse,
			getreport.NewResponse,
		),
		"gettariffs.Request": benchOf(
			sample.GetTariffsRequest,
			gettariffs.NewRequest,
		),
		"gettariffs.Response": benchOf(
			sample.GetTariffsResponse,
			gettariffs.NewResponse,
		),
		"gettransactionstatus.Request": benchOf(
			sample.GetTransactionStatusRequest,
			testutil.NoError(gettransactionstatus.NewRequest),
		),
		"gettransactionstatus.Response": benchOf(
			sample.GetTransactionStatusResponse,
			testutil.NoError(gettransactionstatus.NewResponse),
		),
		"getvariables.Request": benchOf(
			sample.GetVariablesRequest,
			getvariables.NewRequest,
		),
		"getvariables.Response": benchOf(
			sample.GetVariablesResponse,
			getvariables.NewResponse,
		),
		"heartbeat.Request": benchOf(
			sample.HeartbeatRequest,
			testutil.NoError(heartbeat.NewRequest),
		),
		"heartbeat.Response": benchOf(
			sample.HeartbeatResponse,
			testutil.NoError(heartbeat.NewResponse),
		),
		"installcertificate.Request": benchOf(
			sample.InstallCertificateRequest,
			installcertificate.NewRequest,
		),
		"installcertificate.Response": benchOf(
			sample.InstallCertificateResponse,
			installcertificate.NewResponse,
		),
		"logstatusnotification.Request": benchOf(
			sample.LogStatusNotificationRequest,
			logstatusnotification.NewRequest,
		),
		"logstatusnotification.Response": benchOf(
			sample.LogStatusNotificationResponse,
			testutil.NoError(logstatusnotification.NewResponse),
		),
		"metervalues.Request": benchOf(
			sample.MeterValuesRequest,
			metervalues.NewRequest,
		),
		"metervalues.Response": benchOf(
			sample.MeterValuesResponse,
			testutil.NoError(metervalues.NewResponse),
		),
		"notifyallowedenergytransfer.Request": benchOf(
			sample.NotifyAllowedEnergyTransferRequest,
			notifyallowedenergytransfer.NewRequest,
		),
		"notifyallowedenergytransfer.Response": benchOf(
			sample.NotifyAllowedEnergyTransferResponse,
			notifyallowedenergytransfer.NewResponse,
		),
		"notifycharginglimit.Request": benchOf(
			sample.NotifyChargingLimitRequest,
			notifycharginglimit.NewRequest,
		),
		"notifycharginglimit.Response": benchOf(
			sample.NotifyChargingLimitResponse,
			testutil.NoError(notifycharginglimit.NewResponse),
		),
		"notifycustomerinformation.Request": benchOf(
			sample.NotifyCustomerInformationRequest,
			notifycustomerinformation.NewRequest,
		),
		"notifycustomerinformation.Response": benchOf(
			sample.NotifyCustomerInformationResponse,
			testutil.NoError(notifycustomerinformation.NewResponse),
		),
		"notifyderalarm.Request": benchOf(
			sample.NotifyDERAlarmRequest,
			notifyderalarm.NewRequest,
		),
		"notifyderalarm.Response": benchOf(
			sample.NotifyDERAlarmResponse,
			testutil.NoError(notifyderalarm.NewResponse),
		),
		"notifyderstartstop.Request": benchOf(
			sample.NotifyDERStartStopRequest,
			notifyderstartstop.NewRequest,
		),
		"notifyderstartstop.Response": benchOf(
			sample.NotifyDERStartStopResponse,
			testutil.NoError(notifyderstartstop.NewResponse),
		),
		"notifydisplaymessages.Request": benchOf(
			sample.NotifyDisplayMessagesRequest,
			notifydisplaymessages.NewRequest,
		),
		"notifydisplaymessages.Response": benchOf(
			sample.NotifyDisplayMessagesResponse,
			testutil.NoError(notifydisplaymessages.NewResponse),
		),
		"notifyevchargingneeds.Request": benchOf(
			sample.NotifyEVChargingNeedsRequest,
			notifyevchargingneeds.NewRequest,
		),
		"notifyevchargingneeds.Response": benchOf(
			sample.NotifyEVChargingNeedsResponse,
			notifyevchargingneeds.NewResponse,
		),
		"notifyevchargingschedule.Request": benchOf(
			sample.NotifyEVChargingScheduleRequest,
			notifyevchargingschedule.NewRequest,
		),
		"notifyevchargingschedule.Response": benchOf(
			sample.NotifyEVChargingScheduleResponse,
			notifyevchargingschedule.NewResponse,
		),
		"notifyevent.Request": benchOf(
			sample.NotifyEventRequest,
			notifyevent.NewRequest,
		),
		"notifyevent.Response": benchOf(
			sample.NotifyEventResponse,
			testutil.NoError(notifyevent.NewResponse),
		),
		"notifymonitoringreport.Request": benchOf(
			sample.NotifyMonitoringReportRequest,
			notifymonitoringreport.NewRequest,
		),
		"notifymonitoringreport.Response": benchOf(
			sample.NotifyMonitoringReportResponse,
			testutil.NoError(notifymonitoringreport.NewResponse),
		),
		"notifyperiodiceventstream.Request": benchOf(
			sample.NotifyPeriodicEventStreamRequest,
			notifyperiodiceventstream.NewRequest,
		),
		"notifyprioritycharging.Request": benchOf(
			sample.NotifyPriorityChargingRequest,
			testutil.NoError(notifyprioritycharging.NewRequest),
		),
		"notifyprioritycharging.Response": benchOf(
			sample.NotifyPriorityChargingResponse,
			testutil.NoError(notifyprioritycharging.NewResponse),
		),
		"notifyreport.Request": benchOf(
			sample.NotifyReportRequest,
			notifyreport.NewRequest,
		),
		"notifyreport.Response": benchOf(
			sample.NotifyReportResponse,
			testutil.NoError(notifyreport.NewResponse),
		),
		"notifysettlement.Request": benchOf(
			sample.NotifySettlementRequest,
			notifysettlement.NewRequest,
		),
		"notifysettlement.Response": benchOf(
			sample.NotifySettlementResponse,
			testutil.NoError(notifysettlement.NewResponse),
		),
		"notifywebpaymentstarted.Request": benchOf(
			sample.NotifyWebPaymentStartedRequest,
			notifywebpaymentstarted.NewRequest,
		),
		"notifywebpaymentstarted.Response": benchOf(
			sample.NotifyWebPaymentStartedResponse,
			testutil.NoError(notifywebpaymentstarted.NewResponse),
		),
		"openperiodiceventstream.Request": benchOf(
			sample.OpenPeriodicEventStreamRequest,
			testutil.NoError(openperiodiceventstream.NewRequest),
		),
		"openperiodiceventstream.Response": benchOf(
			sample.OpenPeriodicEventStreamResponse,
			openperiodiceventstream.NewResponse,
		),
		"publishfirmware.Request": benchOf(
			sample.PublishFirmwareRequest,
			publishfirmware.NewRequest,
		),
		"publishfirmware.Response": benchOf(
			sample.PublishFirmwareResponse,
			publishfirmware.NewResponse,
		),
		"publishfirmwarestatusnotification.Request": benchOf(
			sample.PublishFirmwareStatusNotificationRequest,
			publishfirmwarestatusnotification.NewRequest,
		),
		"publishfirmwarestatusnotification.Response": benchOf(
			sample.PublishFirmwareStatusNotificationResponse,
			testutil.NoError(publishfirmwarestatusnotification.NewResponse),
		),
		"pulldynamicscheduleupdate.Request": benchOf(
			sample.PullDynamicScheduleUpdateRequest,
			testutil.NoError(pulldynamicscheduleupdate.NewRequest),
		),
		"pulldynamicscheduleupdate.Response": benchOf(
			sample.PullDynamicScheduleUpdateResponse,
			pulldynamicscheduleupdate.NewResponse,
		),
		"reportchargingprofiles.Request": benchOf(
			sample.ReportChargingProfilesRequest,
			reportchargingprofiles.NewRequest,
		),
		"reportchargingprofiles.Response": benchOf(
			sample.ReportChargingProfilesResponse,
			testutil.NoError(reportchargingprofiles.NewResponse),
		),
		"reportdercontrol.Request": benchOf(
			sample.ReportDERControlRequest,
			reportdercontrol.NewRequest,
		),
		"reportdercontrol.Response": benchOf(
			sample.ReportDERControlResponse,
			testutil.NoError(reportdercontrol.NewResponse),
		),
		"requestbatteryswap.Request": benchOf(
			sample.RequestBatterySwapRequest,
			testutil.NoError(requestbatteryswap.NewRequest),
		),
		"requestbatteryswap.Response": benchOf(
			sample.RequestBatterySwapResponse,
			requestbatteryswap.NewResponse,
		),
		"requeststarttransaction.Request": benchOf(
			sample.RequestStartTransactionRequest,
			requeststarttransaction.NewRequest,
		),
		"requeststarttransaction.Response": benchOf(
			sample.RequestStartTransactionResponse,
			requeststarttransaction.NewResponse,
		),
		"requeststoptransaction.Request": benchOf(
			sample.RequestStopTransactionRequest,
			testutil.NoError(requeststoptransaction.NewRequest),
		),
		"requeststoptransaction.Response": benchOf(
			sample.RequestStopTransactionResponse,
			requeststoptransaction.NewResponse,
		),
		"reservationstatusupdate.Request": benchOf(
			sample.ReservationStatusUpdateRequest,
			reservationstatusupdate.NewRequest,
		),
		"reservationstatusupdate.Response": benchOf(
			sample.ReservationStatusUpdateResponse,
			testutil.NoError(reservationstatusupdate.NewResponse),
		),
		"reservenow.Request": benchOf(
			sample.ReserveNowRequest,
			reservenow.NewRequest,
		),
		"reservenow.Response": benchOf(
			sample.ReserveNowResponse,
			reservenow.NewResponse,
		),
		"reset.Request": benchOf(
			sample.ResetRequest,
			reset.NewRequest,
		),
		"reset.Response": benchOf(
			sample.ResetResponse,
			reset.NewResponse,
		),
		"securityeventnotification.Request": benchOf(
			sample.SecurityEventNotificationRequest,
			testutil.NoError(securityeventnotification.NewRequest),
		),
		"securityeventnotification.Response": benchOf(
			sample.SecurityEventNotificationResponse,
			testutil.NoError(securityeventnotification.NewResponse),
		),
		"sendlocallist.Request": benchOf(
			sample.SendLocalListRequest,
			sendlocallist.NewRequest,
		),
		"sendlocallist.Response": benchOf(
			sample.SendLocalListResponse,
			sendlocallist.NewResponse,
		),
		"setchargingprofile.Request": benchOf(
			sample.SetChargingProfileRequest,
			setchargingprofile.NewRequest,
		),
		"setchargingprofile.Response": benchOf(
			sample.SetChargingProfileResponse,
			setchargingprofile.NewResponse,
		),
		"setdefaulttariff.Request": benchOf(
			sample.SetDefaultTariffRequest,
			setdefaulttariff.NewRequest,
		),
		"setdefaulttariff.Response": benchOf(
			sample.SetDefaultTariffResponse,
			setdefaulttariff.NewResponse,
		),
		"setdercontrol.Request": benchOf(
			sample.SetDERControlRequest,
			setdercontrol.NewRequest,
		),
		"setdercontrol.Response": benchOf(
			sample.SetDERControlResponse,
			setdercontrol.NewResponse,
		),
		"setdisplaymessage.Request": benchOf(
			sample.SetDisplayMessageRequest,
			setdisplaymessage.NewRequest,
		),
		"setdisplaymessage.Response": benchOf(
			sample.SetDisplayMessageResponse,
			setdisplaymessage.NewResponse,
		),
		"setmonitoringbase.Request": benchOf(
			sample.SetMonitoringBaseRequest,
			setmonitoringbase.NewRequest,
		),
		"setmonitoringbase.Response": benchOf(
			sample.SetMonitoringBaseResponse,
			setmonitoringbase.NewResponse,
		),
		"setmonitoringlevel.Request": benchOf(
			sample.SetMonitoringLevelRequest,
			setmonitoringlevel.NewRequest,
		),
		"setmonitoringlevel.Response": benchOf(
			sample.SetMonitoringLevelResponse,
			setmonitoringlevel.NewResponse,
		),
		"setnetworkprofile.Request": benchOf(
			sample.SetNetworkProfileRequest,
			setnetworkprofile.NewRequest,
		),
		"setnetworkprofile.Response": benchOf(
			sample.SetNetworkProfileResponse,
			setnetworkprofile.NewResponse,
		),
		"setvariablemonitoring.Request": benchOf(
			sample.SetVariableMonitoringRequest,
			setvariablemonitoring.NewRequest,
		),
		"setvariablemonitoring.Response": benchOf(
			sample.SetVariableMonitoringResponse,
			setvariablemonitoring.NewResponse,
		),
		"setvariables.Request": benchOf(
			sample.SetVariablesRequest,
			setvariables.NewRequest,
		),
		"setvariables.Response": benchOf(
			sample.SetVariablesResponse,
			setvariables.NewResponse,
		),
		"signcertificate.Request": benchOf(
			sample.SignCertificateRequest,
			signcertificate.NewRequest,
		),
		"signcertificate.Response": benchOf(
			sample.SignCertificateResponse,
			signcertificate.NewResponse,
		),
		"statusnotification.Request": benchOf(
			sample.StatusNotificationRequest,
			statusnotification.NewRequest,
		),
		"statusnotification.Response": benchOf(
			sample.StatusNotificationResponse,
			testutil.NoError(statusnotification.NewResponse),
		),
		"transactionevent.Request": benchOf(
			sample.TransactionEventRequest,
			transactionevent.NewRequest,
		),
		"transactionevent.Response": benchOf(
			sample.TransactionEventResponse,
			transactionevent.NewResponse,
		),
		"triggermessage.Request": benchOf(
			sample.TriggerMessageRequest,
			triggermessage.NewRequest,
		),
		"triggermessage.Response": benchOf(
			sample.TriggerMessageResponse,
			triggermessage.NewResponse,
		),
		"unlockconnector.Request": benchOf(
			sample.UnlockConnectorRequest,
			unlockconnector.NewRequest,
		),
		"unlockconnector.Response": benchOf(
			sample.UnlockConnectorResponse,
			unlockconnector.NewResponse,
		),
		"unpublishfirmware.Request": benchOf(
			sample.UnpublishFirmwareRequest,
			testutil.NoError(unpublishfirmware.NewRequest),
		),
		"unpublishfirmware.Response": benchOf(
			sample.UnpublishFirmwareResponse,
			unpublishfirmware.NewResponse,
		),
		"updatedynamicschedule.Request": benchOf(
			sample.UpdateDynamicScheduleRequest,
			testutil.NoError(updatedynamicschedule.NewRequest),
		),
		"updatedynamicschedule.Response": benchOf(
			sample.UpdateDynamicScheduleResponse,
			updatedynamicschedule.NewResponse,
		),
		"updatefirmware.Request": benchOf(
			sample.UpdateFirmwareRequest,
			updatefirmware.NewRequest,
		),
		"updatefirmware.Response": benchOf(
			sample.UpdateFirmwareResponse,
			updatefirmware.NewResponse,
		),
		"useprioritycharging.Request": benchOf(
			sample.UsePriorityChargingRequest,
			testutil.NoError(useprioritycharging.NewRequest),
		),
		"useprioritycharging.Response": benchOf(
			sample.UsePriorityChargingResponse,
			useprioritycharging.NewResponse,
		),
		"vatnumbervalidation.Request": benchOf(
			sample.VatNumberValidationRequest,
			vatnumbervalidation.NewRequest,
		),
		"vatnumbervalidation.Response": benchOf(
			sample.VatNumberValidationResponse,
			vatnumbervalidation.NewResponse,
		),
	}

	for _, name := range slices.Sorted(maps.Keys(benchmarks)) {
		b.Run(name, benchmarks[name])
	}
}
