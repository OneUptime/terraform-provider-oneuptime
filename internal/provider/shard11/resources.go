package shard11

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard11", []OrderedResource{
        {Order: 27, New: NewSecurityCaseResource},
        {Order: 39, New: NewDataStoreFeedResource},
        {Order: 46, New: NewCheckSettingResource},
        {Order: 59, New: NewTableOwnerRuleResource},
        {Order: 115, New: NewIncidentTemplateTeamOwnerResource},
        {Order: 133, New: NewAlertFeedResource},
        {Order: 181, New: NewIncidentEpisodeOwnerRuleResource},
        {Order: 305, New: NewOnCallDutyPolicyFeedResource},
        {Order: 353, New: NewAlertVideoCallResource},
        {Order: 376, New: NewDockerHostResource},
        {Order: 422, New: NewCephClusterTeamOwnerResource},
        {Order: 426, New: NewStorageArrayUserOwnerResource},
        {Order: 463, New: NewDatabaseLabelRuleResource},
        {Order: 465, New: NewQueueResource},
    }, nil)
}
