package shard20

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard20", []OrderedDataSource{
        {Order: 63, New: NewComplianceSettingDataSource},
        {Order: 126, New: NewIncomingCallPolicyDataSource},
        {Order: 153, New: NewIncidentPostmortemTemplateDataSource},
        {Order: 188, New: NewAlertEpisodeOnCallRuleDataSource},
        {Order: 228, New: NewServiceLevelObjectiveUserOwnerDataSource},
        {Order: 233, New: NewSloLabelRuleDataSource},
        {Order: 298, New: NewScheduledMaintenanceFeedDataSource},
        {Order: 307, New: NewRunbookTeamOwnerDataSource},
        {Order: 334, New: NewWebhookLogDataSource},
        {Order: 351, New: NewOnCallScheduleLayerDataSource},
        {Order: 354, New: NewOnCallScheduleUserOwnerDataSource},
        {Order: 358, New: NewOnCallDutyPolicyUserOwnerDataSource},
        {Order: 365, New: NewIncomingCallPolicyLabelRuleDataSource},
        {Order: 379, New: NewAiAgentTaskPullRequestDataSource},
        {Order: 455, New: NewNetworkSiteTeamOwnerDataSource},
        {Order: 459, New: NewNetworkSiteStatusEventDataSource},
        {Order: 548, New: NewSpanDataSource},
    }, nil)
}
