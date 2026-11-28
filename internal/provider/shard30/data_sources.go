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
        {Order: 274, New: NewMonitorStatusEventDataSource},
        {Order: 352, New: NewScheduledMaintenanceExternalCalendarDataSource},
        {Order: 361, New: NewIncomingCallPolicyUserOwnerDataSource},
        {Order: 393, New: NewDsymFileDataSource},
        {Order: 394, New: NewInventoryItemDataSource},
        {Order: 411, New: NewWorkspaceNotificationSummaryDataSource},
        {Order: 414, New: NewKubernetesClusterFeedDataSource},
        {Order: 417, New: NewCephClusterFeedDataSource},
        {Order: 444, New: NewNetworkAlertPolicyDataSource},
        {Order: 449, New: NewNetworkInterfaceDataSource},
        {Order: 559, New: NewEscalationRuleUserLegacyDataSource},
        {Order: 572, New: NewDsymFileLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 122, Name: "escalation_rule_user", LegacyName: "users_on_call_duty_escalation_rule", New: NewEscalationRuleUserDataSource, NewLegacy: NewEscalationRuleUserLegacyDataSource},
        {Order: 393, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileDataSource, NewLegacy: NewDsymFileLegacyDataSource},
    })
}
