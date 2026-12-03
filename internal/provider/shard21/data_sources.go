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
        {Order: 409, New: NewDashboardPlaylistDataSource},
        {Order: 417, New: NewMonitorFeedDataSource},
        {Order: 425, New: NewProxmoxClusterFeedDataSource},
        {Order: 431, New: NewServiceAiNoteDataSource},
        {Order: 512, New: NewCloudCostGroupDataSource},
        {Order: 536, New: NewQueueDataSource},
        {Order: 550, New: NewSloHistoryDataSource},
        {Order: 560, New: NewChangeEventDataSource},
    }, nil)
}
