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
        {Order: 306, New: NewOnCallDutyPolicyFeedResource},
        {Order: 355, New: NewAlertVideoCallResource},
        {Order: 378, New: NewDockerHostResource},
        {Order: 424, New: NewCephClusterTeamOwnerResource},
        {Order: 428, New: NewStorageArrayUserOwnerResource},
        {Order: 465, New: NewDatabaseLabelRuleResource},
        {Order: 467, New: NewQueueResource},
    }, nil)
}
