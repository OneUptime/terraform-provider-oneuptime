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
        {Order: 286, New: NewScheduledMaintenanceTeamOwnerResource},
        {Order: 294, New: NewRecommendationDismissalResource},
        {Order: 398, New: NewNetworkDeviceLinkRuleResource},
        {Order: 403, New: NewDockerHostTeamOwnerResource},
        {Order: 442, New: NewCloudAccountResource},
        {Order: 444, New: NewCloudCostViewResource},
        {Order: 458, New: NewDatabaseResource},
        {Order: 466, New: NewQueueTeamOwnerResource},
    }, nil)
}
