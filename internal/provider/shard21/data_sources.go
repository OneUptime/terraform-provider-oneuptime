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
        {Order: 285, New: NewSubscriberNotificationTemplateDataSource},
        {Order: 287, New: NewStatusPageFooterLinkDataSource},
        {Order: 301, New: NewWorkflowTeamOwnerDataSource},
        {Order: 407, New: NewDashboardPlaylistDataSource},
        {Order: 415, New: NewMonitorFeedDataSource},
        {Order: 423, New: NewProxmoxClusterFeedDataSource},
        {Order: 429, New: NewServiceAiNoteDataSource},
        {Order: 510, New: NewCloudCostGroupDataSource},
        {Order: 534, New: NewQueueDataSource},
        {Order: 548, New: NewSloHistoryDataSource},
        {Order: 558, New: NewChangeEventDataSource},
    }, nil)
}
