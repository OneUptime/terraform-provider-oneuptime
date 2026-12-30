package shard22

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard22", []OrderedResource{
        {Order: 38, New: NewApiKeyResource},
        {Order: 54, New: NewCloudCostLineItemResource},
        {Order: 96, New: NewComplianceSettingResource},
        {Order: 128, New: NewDockerSwarmClusterUserOwnerResource},
        {Order: 156, New: NewIncidentEpisodeOnCallRuleResource},
        {Order: 164, New: NewIncidentEpisodeStateTimelineResource},
        {Order: 183, New: NewIncidentPrivacyRuleResource},
        {Order: 190, New: NewIncidentStateResource},
        {Order: 265, New: NewOidCollectionTemplateResource},
        {Order: 289, New: NewOnCallPolicyOwnerRuleResource},
        {Order: 332, New: NewSavedProductAnalyticsViewResource},
        {Order: 359, New: NewScheduledMaintenanceTemplateUserOwnerResource},
        {Order: 370, New: NewSecurityCasePriorityResource},
        {Order: 393, New: NewServiceFeedResource},
        {Order: 470, New: NewWorkflowOwnerRuleResource},
    }, nil)
}
