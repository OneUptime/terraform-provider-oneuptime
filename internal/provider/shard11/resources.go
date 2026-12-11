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
        {Order: 311, New: NewOnCallDutyPolicyFeedResource},
        {Order: 360, New: NewAlertVideoCallResource},
        {Order: 383, New: NewDockerHostResource},
        {Order: 429, New: NewCephClusterTeamOwnerResource},
        {Order: 433, New: NewStorageArrayUserOwnerResource},
        {Order: 471, New: NewDatabaseLabelRuleResource},
        {Order: 473, New: NewQueueResource},
    }, nil)
}
