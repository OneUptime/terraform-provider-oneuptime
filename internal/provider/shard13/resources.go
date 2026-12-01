package shard13

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard13", []OrderedResource{
        {Order: 31, New: NewSecurityCaseEvidenceResource},
        {Order: 120, New: NewIncidentMemberResource},
        {Order: 124, New: NewPostmortemStatusResource},
        {Order: 148, New: NewAlertGroupingRuleResource},
        {Order: 167, New: NewIncidentEpisodeInternalNoteResource},
        {Order: 168, New: NewIncidentEpisodeFeedResource},
        {Order: 185, New: NewIncidentMeasurementResource},
        {Order: 219, New: NewDockerSwarmClusterOwnerRuleResource},
        {Order: 287, New: NewScheduledMaintenanceTeamOwnerResource},
        {Order: 295, New: NewRecommendationDismissalResource},
        {Order: 400, New: NewNetworkDeviceLinkRuleResource},
        {Order: 405, New: NewDockerHostTeamOwnerResource},
        {Order: 444, New: NewCloudAccountResource},
        {Order: 446, New: NewCloudCostViewResource},
        {Order: 460, New: NewDatabaseResource},
        {Order: 468, New: NewQueueTeamOwnerResource},
    }, nil)
}
