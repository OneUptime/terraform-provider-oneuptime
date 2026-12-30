package shard21

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard21", []OrderedDataSource{
        {Order: 59, New: NewChangeEventDataSource},
        {Order: 65, New: NewCloudCostGroupDataSource},
        {Order: 94, New: NewDashboardPlaylistDataSource},
        {Order: 140, New: NewWarehouseJobDataSource},
        {Order: 169, New: NewFormDomainDataSource},
        {Order: 192, New: NewIncidentEpisodeMemberDataSource},
        {Order: 226, New: NewIncidentSlaDataSource},
        {Order: 273, New: NewQueueDataSource},
        {Order: 285, New: NewMonitorFeedDataSource},
        {Order: 359, New: NewPodmanHostOwnerRuleDataSource},
        {Order: 371, New: NewProxmoxClusterFeedDataSource},
        {Order: 421, New: NewSecurityCaseDataSource},
        {Order: 455, New: NewServiceAiNoteDataSource},
        {Order: 471, New: NewSloHistoryDataSource},
        {Order: 480, New: NewStatusPageFooterLinkDataSource},
        {Order: 497, New: NewSubscriberNotificationTemplateDataSource},
        {Order: 551, New: NewWorkflowTeamOwnerDataSource},
    }, nil)
}
