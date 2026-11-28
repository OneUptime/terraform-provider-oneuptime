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
        {Order: 239, New: NewDashboardLabelRuleResource},
        {Order: 276, New: NewRunnerUserOwnerResource},
        {Order: 280, New: NewStatusPageSsoResource},
        {Order: 300, New: NewOnCallScheduleLayerResource},
        {Order: 314, New: NewIncomingCallPolicyLabelRuleResource},
        {Order: 340, New: NewTableViewResource},
        {Order: 344, New: NewDashboardSsoResource},
        {Order: 361, New: NewStorageArrayFeedResource},
        {Order: 406, New: NewPodmanHostTeamOwnerResource},
        {Order: 415, New: NewOpenstackCloudUserOwnerResource},
        {Order: 495, New: NewOpenstackCloudUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 415, Name: "openstack_cloud_user_owner", LegacyName: "open_stack_cloud_user_owner", New: NewOpenstackCloudUserOwnerResource, NewLegacy: NewOpenstackCloudUserOwnerLegacyResource},
    })
}
