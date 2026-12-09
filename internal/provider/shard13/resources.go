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
        {Order: 222, New: NewDockerSwarmClusterOwnerRuleResource},
        {Order: 290, New: NewScheduledMaintenanceTeamOwnerResource},
        {Order: 298, New: NewRecommendationDismissalResource},
        {Order: 405, New: NewNetworkDeviceLinkRuleResource},
        {Order: 410, New: NewDockerHostTeamOwnerResource},
        {Order: 449, New: NewCloudAccountResource},
        {Order: 451, New: NewCloudCostViewResource},
        {Order: 465, New: NewDatabaseResource},
        {Order: 473, New: NewQueueTeamOwnerResource},
    }, nil)
}
