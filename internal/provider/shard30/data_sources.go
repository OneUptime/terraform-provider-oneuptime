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
        {Order: 187, New: NewAlertLabelRuleDataSource},
        {Order: 204, New: NewIncidentOnCallRuleDataSource},
        {Order: 215, New: NewIncidentEpisodePrivacyRuleDataSource},
        {Order: 225, New: NewServiceLevelObjectiveDataSource},
        {Order: 277, New: NewMonitorStatusEventDataSource},
        {Order: 355, New: NewScheduledMaintenanceExternalCalendarDataSource},
        {Order: 364, New: NewIncomingCallPolicyUserOwnerDataSource},
        {Order: 396, New: NewDsymFileDataSource},
        {Order: 397, New: NewInventoryItemDataSource},
        {Order: 415, New: NewWorkspaceNotificationSummaryDataSource},
        {Order: 418, New: NewKubernetesClusterFeedDataSource},
        {Order: 421, New: NewCephClusterFeedDataSource},
        {Order: 448, New: NewNetworkAlertPolicyDataSource},
        {Order: 453, New: NewNetworkInterfaceDataSource},
        {Order: 563, New: NewEscalationRuleUserLegacyDataSource},
        {Order: 577, New: NewDsymFileLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 122, Name: "escalation_rule_user", LegacyName: "users_on_call_duty_escalation_rule", New: NewEscalationRuleUserDataSource, NewLegacy: NewEscalationRuleUserLegacyDataSource},
        {Order: 396, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileDataSource, NewLegacy: NewDsymFileLegacyDataSource},
    })
}
