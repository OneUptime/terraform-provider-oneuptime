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
        {Order: 295, New: NewScheduledMaintenanceFeedDataSource},
        {Order: 304, New: NewRunbookTeamOwnerDataSource},
        {Order: 331, New: NewWebhookLogDataSource},
        {Order: 348, New: NewOnCallScheduleLayerDataSource},
        {Order: 351, New: NewOnCallScheduleUserOwnerDataSource},
        {Order: 355, New: NewOnCallDutyPolicyUserOwnerDataSource},
        {Order: 362, New: NewIncomingCallPolicyLabelRuleDataSource},
        {Order: 376, New: NewAiAgentTaskPullRequestDataSource},
        {Order: 451, New: NewNetworkSiteTeamOwnerDataSource},
        {Order: 455, New: NewNetworkSiteStatusEventDataSource},
        {Order: 544, New: NewSpanDataSource},
    }, nil)
}
