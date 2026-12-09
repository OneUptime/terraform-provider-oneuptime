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
        {Order: 299, New: NewScheduledMaintenanceFeedDataSource},
        {Order: 308, New: NewRunbookTeamOwnerDataSource},
        {Order: 335, New: NewWebhookLogDataSource},
        {Order: 352, New: NewOnCallScheduleLayerDataSource},
        {Order: 357, New: NewOnCallScheduleUserOwnerDataSource},
        {Order: 361, New: NewOnCallDutyPolicyUserOwnerDataSource},
        {Order: 368, New: NewIncomingCallPolicyLabelRuleDataSource},
        {Order: 382, New: NewAiAgentTaskPullRequestDataSource},
        {Order: 458, New: NewNetworkSiteTeamOwnerDataSource},
        {Order: 462, New: NewNetworkSiteStatusEventDataSource},
        {Order: 551, New: NewSpanDataSource},
    }, nil)
}
