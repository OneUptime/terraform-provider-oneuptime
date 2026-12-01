package shard18

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard18", []OrderedResource{
        {Order: 54, New: NewBiToolResource},
        {Order: 67, New: NewCloudWafResource},
        {Order: 81, New: NewTracePipelineResource},
        {Order: 118, New: NewIncidentUserOwnerResource},
        {Order: 121, New: NewIncidentSeverityResource},
        {Order: 123, New: NewIncidentPostmortemTemplateResource},
        {Order: 143, New: NewAlertEpisodeStateTimelineResource},
        {Order: 153, New: NewAlertPrivacyRuleResource},
        {Order: 160, New: NewIncidentEpisodeResource},
        {Order: 199, New: NewAlertReminderRuleResource},
        {Order: 205, New: NewStatusPageLabelRuleResource},
        {Order: 215, New: NewKubernetesClusterOwnerRuleResource},
        {Order: 240, New: NewDashboardLabelRuleResource},
        {Order: 277, New: NewRunnerUserOwnerResource},
        {Order: 281, New: NewStatusPageSsoResource},
        {Order: 301, New: NewOnCallScheduleLayerResource},
        {Order: 315, New: NewIncomingCallPolicyLabelRuleResource},
        {Order: 342, New: NewTableViewResource},
        {Order: 346, New: NewDashboardSsoResource},
        {Order: 363, New: NewStorageArrayFeedResource},
        {Order: 408, New: NewPodmanHostTeamOwnerResource},
        {Order: 417, New: NewOpenstackCloudUserOwnerResource},
        {Order: 498, New: NewOpenstackCloudUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 417, Name: "openstack_cloud_user_owner", LegacyName: "open_stack_cloud_user_owner", New: NewOpenstackCloudUserOwnerResource, NewLegacy: NewOpenstackCloudUserOwnerLegacyResource},
    })
}
