package shard18

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard18", []OrderedResource{
        {Order: 19, New: NewAlertEpisodeStateTimelineResource},
        {Order: 32, New: NewAlertPrivacyRuleResource},
        {Order: 33, New: NewAlertReminderRuleResource},
        {Order: 72, New: NewDashboardLabelRuleResource},
        {Order: 79, New: NewDashboardSsoResource},
        {Order: 86, New: NewBiToolResource},
        {Order: 151, New: NewIncidentEpisodeResource},
        {Order: 177, New: NewIncidentUserOwnerResource},
        {Order: 181, New: NewIncidentPostmortemTemplateResource},
        {Order: 187, New: NewIncidentSeverityResource},
        {Order: 199, New: NewIncomingCallPolicyLabelRuleResource},
        {Order: 216, New: NewKubernetesClusterOwnerRuleResource},
        {Order: 298, New: NewOnCallScheduleLayerResource},
        {Order: 306, New: NewOpenstackCloudUserOwnerResource},
        {Order: 312, New: NewPodmanHostTeamOwnerResource},
        {Order: 343, New: NewRunnerUserOwnerResource},
        {Order: 363, New: NewCloudWafResource},
        {Order: 417, New: NewStatusPageLabelRuleResource},
        {Order: 427, New: NewStatusPageSsoResource},
        {Order: 432, New: NewStorageArrayFeedResource},
        {Order: 437, New: NewTableViewResource},
        {Order: 454, New: NewTracePipelineResource},
        {Order: 501, New: NewOpenstackCloudUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 306, Name: "openstack_cloud_user_owner", LegacyName: "open_stack_cloud_user_owner", New: NewOpenstackCloudUserOwnerResource, NewLegacy: NewOpenstackCloudUserOwnerLegacyResource},
    })
}
