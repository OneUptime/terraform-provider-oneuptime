package shard22

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard22", []OrderedResource{
        {Order: 11, New: NewApiKeyResource},
        {Order: 32, New: NewSecurityCasePriorityResource},
        {Order: 47, New: NewComplianceSettingResource},
        {Order: 107, New: NewIncidentStateResource},
        {Order: 166, New: NewIncidentEpisodeStateTimelineResource},
        {Order: 177, New: NewIncidentPrivacyRuleResource},
        {Order: 181, New: NewIncidentEpisodeOnCallRuleResource},
        {Order: 240, New: NewWorkflowOwnerRuleResource},
        {Order: 296, New: NewScheduledMaintenanceTemplateUserOwnerResource},
        {Order: 315, New: NewOnCallPolicyOwnerRuleResource},
        {Order: 376, New: NewServiceFeedResource},
        {Order: 390, New: NewOidCollectionTemplateResource},
        {Order: 423, New: NewDockerSwarmClusterUserOwnerResource},
        {Order: 454, New: NewCloudCostLineItemResource},
        {Order: 483, New: NewSavedProductAnalyticsViewResource},
    }, nil)
}
