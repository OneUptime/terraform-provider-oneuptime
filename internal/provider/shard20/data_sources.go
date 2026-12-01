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
        {Order: 186, New: NewAlertEpisodeOnCallRuleDataSource},
        {Order: 226, New: NewServiceLevelObjectiveUserOwnerDataSource},
        {Order: 231, New: NewSloLabelRuleDataSource},
        {Order: 296, New: NewScheduledMaintenanceFeedDataSource},
        {Order: 305, New: NewRunbookTeamOwnerDataSource},
        {Order: 332, New: NewWebhookLogDataSource},
        {Order: 349, New: NewOnCallScheduleLayerDataSource},
        {Order: 352, New: NewOnCallScheduleUserOwnerDataSource},
        {Order: 356, New: NewOnCallDutyPolicyUserOwnerDataSource},
        {Order: 363, New: NewIncomingCallPolicyLabelRuleDataSource},
        {Order: 377, New: NewAiAgentTaskPullRequestDataSource},
        {Order: 453, New: NewNetworkSiteTeamOwnerDataSource},
        {Order: 457, New: NewNetworkSiteStatusEventDataSource},
        {Order: 546, New: NewSpanDataSource},
    }, nil)
}
