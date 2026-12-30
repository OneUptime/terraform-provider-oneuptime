package shard11

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard11", []OrderedResource{
        {Order: 20, New: NewAlertFeedResource},
        {Order: 37, New: NewAlertVideoCallResource},
        {Order: 48, New: NewCephClusterTeamOwnerResource},
        {Order: 83, New: NewTableOwnerRuleResource},
        {Order: 95, New: NewCheckSettingResource},
        {Order: 103, New: NewDataStoreFeedResource},
        {Order: 111, New: NewDatabaseLabelRuleResource},
        {Order: 117, New: NewDockerHostResource},
        {Order: 158, New: NewIncidentEpisodeOwnerRuleResource},
        {Order: 192, New: NewIncidentTemplateTeamOwnerResource},
        {Order: 230, New: NewQueueResource},
        {Order: 287, New: NewOnCallDutyPolicyFeedResource},
        {Order: 365, New: NewSecurityCaseResource},
        {Order: 436, New: NewStorageArrayUserOwnerResource},
    }, nil)
}
