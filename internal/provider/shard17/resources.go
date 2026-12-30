package shard17

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard17", []OrderedResource{
        {Order: 10, New: NewAlertEpisodeInternalNoteResource},
        {Order: 49, New: NewCephClusterUserOwnerResource},
        {Order: 71, New: NewDashboardDomainResource},
        {Order: 162, New: NewIncidentEpisodePublicNoteResource},
        {Order: 174, New: NewIncidentOwnerRuleResource},
        {Order: 193, New: NewIncidentTemplateUserOwnerResource},
        {Order: 238, New: NewMetricTypeResource},
        {Order: 259, New: NewNetworkDeviceDiagnosticResource},
        {Order: 304, New: NewOpenstackCloudOwnerRuleResource},
        {Order: 309, New: NewPodmanHostFeedResource},
        {Order: 327, New: NewRumApplicationResource},
        {Order: 354, New: NewScheduledEventPublicNoteResource},
        {Order: 356, New: NewScheduledMaintenanceStateResource},
        {Order: 388, New: NewServerlessFunctionTeamOwnerResource},
        {Order: 394, New: NewServiceLabelRuleResource},
        {Order: 412, New: NewStatusPageDomainResource},
        {Order: 426, New: NewStatusPageScimResource},
        {Order: 459, New: NewVideoCallConnectionResource},
        {Order: 499, New: NewOpenstackCloudOwnerRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 304, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleResource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyResource},
    })
}
