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
        {Order: 212, New: NewServiceLabelRuleResource},
        {Order: 220, New: NewOpenstackCloudOwnerRuleResource},
        {Order: 247, New: NewStatusPageDomainResource},
        {Order: 259, New: NewScheduledMaintenanceStateResource},
        {Order: 262, New: NewScheduledEventPublicNoteResource},
        {Order: 285, New: NewStatusPageScimResource},
        {Order: 348, New: NewDashboardDomainResource},
        {Order: 357, New: NewVideoCallConnectionResource},
        {Order: 369, New: NewPodmanHostFeedResource},
        {Order: 377, New: NewMetricTypeResource},
        {Order: 394, New: NewNetworkDeviceDiagnosticResource},
        {Order: 429, New: NewCephClusterUserOwnerResource},
        {Order: 444, New: NewServerlessFunctionTeamOwnerResource},
        {Order: 476, New: NewRumApplicationResource},
        {Order: 485, New: NewOpenstackCloudOwnerRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 220, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleResource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyResource},
    })
}
