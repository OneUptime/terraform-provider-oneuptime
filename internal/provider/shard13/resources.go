package shard13

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard13", []OrderedResource{
        {Order: 21, New: NewAlertGroupingRuleResource},
        {Order: 50, New: NewCloudAccountResource},
        {Order: 57, New: NewCloudCostViewResource},
        {Order: 108, New: NewDatabaseResource},
        {Order: 121, New: NewDockerHostTeamOwnerResource},
        {Order: 126, New: NewDockerSwarmClusterOwnerRuleResource},
        {Order: 152, New: NewIncidentEpisodeFeedResource},
        {Order: 153, New: NewIncidentEpisodeInternalNoteResource},
        {Order: 169, New: NewIncidentMeasurementResource},
        {Order: 170, New: NewIncidentMemberResource},
        {Order: 180, New: NewPostmortemStatusResource},
        {Order: 233, New: NewQueueTeamOwnerResource},
        {Order: 263, New: NewNetworkDeviceLinkRuleResource},
        {Order: 326, New: NewRecommendationDismissalResource},
        {Order: 352, New: NewScheduledMaintenanceTeamOwnerResource},
        {Order: 367, New: NewSecurityCaseEvidenceResource},
    }, nil)
}
