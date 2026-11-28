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
        {Order: 158, New: NewFormDomainDataSource},
        {Order: 192, New: NewIncidentEpisodeMemberDataSource},
        {Order: 222, New: NewIncidentSlaDataSource},
        {Order: 247, New: NewPodmanHostOwnerRuleDataSource},
        {Order: 284, New: NewSubscriberNotificationTemplateDataSource},
        {Order: 286, New: NewStatusPageFooterLinkDataSource},
        {Order: 300, New: NewWorkflowTeamOwnerDataSource},
        {Order: 405, New: NewDashboardPlaylistDataSource},
        {Order: 413, New: NewMonitorFeedDataSource},
        {Order: 421, New: NewProxmoxClusterFeedDataSource},
        {Order: 427, New: NewServiceAiNoteDataSource},
        {Order: 508, New: NewCloudCostGroupDataSource},
        {Order: 532, New: NewQueueDataSource},
        {Order: 546, New: NewSloHistoryDataSource},
        {Order: 556, New: NewChangeEventDataSource},
    }, nil)
}
