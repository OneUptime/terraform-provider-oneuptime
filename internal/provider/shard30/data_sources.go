package shard30

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard30", []OrderedDataSource{
        {Order: 53, New: NewDataStoreLabelRuleDataSource},
        {Order: 56, New: NewDataSecurityIssueFeedItemDataSource},
        {Order: 119, New: NewOnCallPolicyCustomFieldDataSource},
        {Order: 122, New: NewEscalationRuleUserDataSource},
        {Order: 130, New: NewIncomingCallLogItemDataSource},
        {Order: 185, New: NewAlertLabelRuleDataSource},
        {Order: 202, New: NewIncidentOnCallRuleDataSource},
        {Order: 213, New: NewIncidentEpisodePrivacyRuleDataSource},
        {Order: 223, New: NewServiceLevelObjectiveDataSource},
        {Order: 275, New: NewMonitorStatusEventDataSource},
        {Order: 353, New: NewScheduledMaintenanceExternalCalendarDataSource},
        {Order: 362, New: NewIncomingCallPolicyUserOwnerDataSource},
        {Order: 394, New: NewDsymFileDataSource},
        {Order: 395, New: NewInventoryItemDataSource},
        {Order: 413, New: NewWorkspaceNotificationSummaryDataSource},
        {Order: 416, New: NewKubernetesClusterFeedDataSource},
        {Order: 419, New: NewCephClusterFeedDataSource},
        {Order: 446, New: NewNetworkAlertPolicyDataSource},
        {Order: 451, New: NewNetworkInterfaceDataSource},
        {Order: 561, New: NewEscalationRuleUserLegacyDataSource},
        {Order: 575, New: NewDsymFileLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 122, Name: "escalation_rule_user", LegacyName: "users_on_call_duty_escalation_rule", New: NewEscalationRuleUserDataSource, NewLegacy: NewEscalationRuleUserLegacyDataSource},
        {Order: 394, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileDataSource, NewLegacy: NewDsymFileLegacyDataSource},
    })
}
