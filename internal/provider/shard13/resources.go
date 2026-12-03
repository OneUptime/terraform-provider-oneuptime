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
        {Order: 402, New: NewNetworkDeviceLinkRuleResource},
        {Order: 407, New: NewDockerHostTeamOwnerResource},
        {Order: 446, New: NewCloudAccountResource},
        {Order: 448, New: NewCloudCostViewResource},
        {Order: 462, New: NewDatabaseResource},
        {Order: 470, New: NewQueueTeamOwnerResource},
    }, nil)
}
