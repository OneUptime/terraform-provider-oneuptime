package shard30

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard30", []OrderedDataSource{
        {Order: 28, New: NewAlertLabelRuleDataSource},
        {Order: 54, New: NewCephClusterFeedDataSource},
        {Order: 125, New: NewDataSecurityIssueFeedItemDataSource},
        {Order: 136, New: NewDataStoreLabelRuleDataSource},
        {Order: 198, New: NewIncidentEpisodePrivacyRuleDataSource},
        {Order: 210, New: NewIncidentOnCallRuleDataSource},
        {Order: 234, New: NewIncomingCallLogItemDataSource},
        {Order: 241, New: NewIncomingCallPolicyUserOwnerDataSource},
        {Order: 244, New: NewInventoryItemDataSource},
        {Order: 254, New: NewKubernetesClusterFeedDataSource},
        {Order: 298, New: NewMonitorStatusEventDataSource},
        {Order: 301, New: NewNetworkAlertPolicyDataSource},
        {Order: 317, New: NewNetworkInterfaceDataSource},
        {Order: 328, New: NewOnCallPolicyCustomFieldDataSource},
        {Order: 332, New: NewEscalationRuleUserDataSource},
        {Order: 398, New: NewScheduledMaintenanceExternalCalendarDataSource},
        {Order: 459, New: NewServiceLevelObjectiveDataSource},
        {Order: 516, New: NewDsymFileDataSource},
        {Order: 557, New: NewWorkspaceNotificationSummaryDataSource},
        {Order: 575, New: NewEscalationRuleUserLegacyDataSource},
        {Order: 583, New: NewDsymFileLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 332, Name: "escalation_rule_user", LegacyName: "users_on_call_duty_escalation_rule", New: NewEscalationRuleUserDataSource, NewLegacy: NewEscalationRuleUserLegacyDataSource},
        {Order: 516, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileDataSource, NewLegacy: NewDsymFileLegacyDataSource},
    })
}
