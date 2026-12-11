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
        {Order: 145, New: NewAlertEpisodeStateTimelineResource},
        {Order: 155, New: NewAlertPrivacyRuleResource},
        {Order: 162, New: NewIncidentEpisodeResource},
        {Order: 201, New: NewAlertReminderRuleResource},
        {Order: 207, New: NewStatusPageLabelRuleResource},
        {Order: 218, New: NewKubernetesClusterOwnerRuleResource},
        {Order: 243, New: NewDashboardLabelRuleResource},
        {Order: 280, New: NewRunnerUserOwnerResource},
        {Order: 284, New: NewStatusPageSsoResource},
        {Order: 304, New: NewOnCallScheduleLayerResource},
        {Order: 320, New: NewIncomingCallPolicyLabelRuleResource},
        {Order: 347, New: NewTableViewResource},
        {Order: 351, New: NewDashboardSsoResource},
        {Order: 368, New: NewStorageArrayFeedResource},
        {Order: 413, New: NewPodmanHostTeamOwnerResource},
        {Order: 422, New: NewOpenstackCloudUserOwnerResource},
        {Order: 504, New: NewOpenstackCloudUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 422, Name: "openstack_cloud_user_owner", LegacyName: "open_stack_cloud_user_owner", New: NewOpenstackCloudUserOwnerResource, NewLegacy: NewOpenstackCloudUserOwnerLegacyResource},
    })
}
