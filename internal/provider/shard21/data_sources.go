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
        {Order: 250, New: NewPodmanHostOwnerRuleDataSource},
        {Order: 288, New: NewSubscriberNotificationTemplateDataSource},
        {Order: 290, New: NewStatusPageFooterLinkDataSource},
        {Order: 304, New: NewWorkflowTeamOwnerDataSource},
        {Order: 412, New: NewDashboardPlaylistDataSource},
        {Order: 420, New: NewMonitorFeedDataSource},
        {Order: 428, New: NewProxmoxClusterFeedDataSource},
        {Order: 434, New: NewServiceAiNoteDataSource},
        {Order: 516, New: NewCloudCostGroupDataSource},
        {Order: 540, New: NewQueueDataSource},
        {Order: 554, New: NewSloHistoryDataSource},
        {Order: 564, New: NewChangeEventDataSource},
    }, nil)
}
