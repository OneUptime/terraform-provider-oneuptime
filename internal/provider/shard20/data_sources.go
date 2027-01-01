package shard20

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard20", []OrderedDataSource{
        {Order: 3, New: NewAiAgentTaskPullRequestDataSource},
        {Order: 17, New: NewAlertEpisodeOnCallRuleDataSource},
        {Order: 121, New: NewComplianceSettingDataSource},
        {Order: 219, New: NewIncidentPostmortemTemplateDataSource},
        {Order: 236, New: NewIncomingCallPolicyDataSource},
        {Order: 238, New: NewIncomingCallPolicyLabelRuleDataSource},
        {Order: 321, New: NewNetworkSiteTeamOwnerDataSource},
        {Order: 323, New: NewNetworkSiteStatusEventDataSource},
        {Order: 343, New: NewOnCallScheduleUserOwnerDataSource},
        {Order: 346, New: NewOnCallScheduleLayerDataSource},
        {Order: 348, New: NewOnCallDutyPolicyUserOwnerDataSource},
        {Order: 389, New: NewRunbookTeamOwnerDataSource},
        {Order: 399, New: NewScheduledMaintenanceFeedDataSource},
        {Order: 463, New: NewSloLabelRuleDataSource},
        {Order: 467, New: NewServiceLevelObjectiveUserOwnerDataSource},
        {Order: 474, New: NewSpanDataSource},
        {Order: 544, New: NewWebhookLogDataSource},
    }, nil)
}
