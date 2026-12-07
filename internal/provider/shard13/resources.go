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
        {Order: 150, New: NewAlertGroupingRuleResource},
        {Order: 169, New: NewIncidentEpisodeInternalNoteResource},
        {Order: 170, New: NewIncidentEpisodeFeedResource},
        {Order: 187, New: NewIncidentMeasurementResource},
        {Order: 221, New: NewDockerSwarmClusterOwnerRuleResource},
        {Order: 289, New: NewScheduledMaintenanceTeamOwnerResource},
        {Order: 297, New: NewRecommendationDismissalResource},
        {Order: 404, New: NewNetworkDeviceLinkRuleResource},
        {Order: 409, New: NewDockerHostTeamOwnerResource},
        {Order: 448, New: NewCloudAccountResource},
        {Order: 450, New: NewCloudCostViewResource},
        {Order: 464, New: NewDatabaseResource},
        {Order: 472, New: NewQueueTeamOwnerResource},
    }, nil)
}
