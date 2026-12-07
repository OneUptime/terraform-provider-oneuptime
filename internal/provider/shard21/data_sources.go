package shard21

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard21", []OrderedDataSource{
        {Order: 30, New: NewSecurityCaseDataSource},
        {Order: 75, New: NewWarehouseJobDataSource},
        {Order: 160, New: NewFormDomainDataSource},
        {Order: 194, New: NewIncidentEpisodeMemberDataSource},
        {Order: 224, New: NewIncidentSlaDataSource},
        {Order: 249, New: NewPodmanHostOwnerRuleDataSource},
        {Order: 287, New: NewSubscriberNotificationTemplateDataSource},
        {Order: 289, New: NewStatusPageFooterLinkDataSource},
        {Order: 303, New: NewWorkflowTeamOwnerDataSource},
        {Order: 411, New: NewDashboardPlaylistDataSource},
        {Order: 419, New: NewMonitorFeedDataSource},
        {Order: 427, New: NewProxmoxClusterFeedDataSource},
        {Order: 433, New: NewServiceAiNoteDataSource},
        {Order: 514, New: NewCloudCostGroupDataSource},
        {Order: 538, New: NewQueueDataSource},
        {Order: 552, New: NewSloHistoryDataSource},
        {Order: 562, New: NewChangeEventDataSource},
    }, nil)
}
