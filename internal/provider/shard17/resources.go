package shard17

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard17", []OrderedResource{
        {Order: 116, New: NewIncidentTemplateUserOwnerResource},
        {Order: 148, New: NewAlertEpisodeInternalNoteResource},
        {Order: 171, New: NewIncidentEpisodePublicNoteResource},
        {Order: 175, New: NewIncidentOwnerRuleResource},
        {Order: 213, New: NewServiceLabelRuleResource},
        {Order: 221, New: NewOpenstackCloudOwnerRuleResource},
        {Order: 248, New: NewStatusPageDomainResource},
        {Order: 260, New: NewScheduledMaintenanceStateResource},
        {Order: 263, New: NewScheduledEventPublicNoteResource},
        {Order: 286, New: NewStatusPageScimResource},
        {Order: 349, New: NewDashboardDomainResource},
        {Order: 358, New: NewVideoCallConnectionResource},
        {Order: 370, New: NewPodmanHostFeedResource},
        {Order: 378, New: NewMetricTypeResource},
        {Order: 395, New: NewNetworkDeviceDiagnosticResource},
        {Order: 430, New: NewCephClusterUserOwnerResource},
        {Order: 445, New: NewServerlessFunctionTeamOwnerResource},
        {Order: 477, New: NewRumApplicationResource},
        {Order: 486, New: NewOpenstackCloudOwnerRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 221, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleResource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyResource},
    })
}
