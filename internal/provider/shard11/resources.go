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
        {Order: 135, New: NewAlertFeedResource},
        {Order: 183, New: NewIncidentEpisodeOwnerRuleResource},
        {Order: 308, New: NewOnCallDutyPolicyFeedResource},
        {Order: 357, New: NewAlertVideoCallResource},
        {Order: 380, New: NewDockerHostResource},
        {Order: 426, New: NewCephClusterTeamOwnerResource},
        {Order: 430, New: NewStorageArrayUserOwnerResource},
        {Order: 467, New: NewDatabaseLabelRuleResource},
        {Order: 469, New: NewQueueResource},
    }, nil)
}
