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
        {Order: 146, New: NewAlertEpisodeInternalNoteResource},
        {Order: 169, New: NewIncidentEpisodePublicNoteResource},
        {Order: 173, New: NewIncidentOwnerRuleResource},
        {Order: 210, New: NewServiceLabelRuleResource},
        {Order: 218, New: NewOpenstackCloudOwnerRuleResource},
        {Order: 245, New: NewStatusPageDomainResource},
        {Order: 257, New: NewScheduledMaintenanceStateResource},
        {Order: 260, New: NewScheduledEventPublicNoteResource},
        {Order: 283, New: NewStatusPageScimResource},
        {Order: 344, New: NewDashboardDomainResource},
        {Order: 353, New: NewVideoCallConnectionResource},
        {Order: 365, New: NewPodmanHostFeedResource},
        {Order: 373, New: NewMetricTypeResource},
        {Order: 390, New: NewNetworkDeviceDiagnosticResource},
        {Order: 425, New: NewCephClusterUserOwnerResource},
        {Order: 440, New: NewServerlessFunctionTeamOwnerResource},
        {Order: 472, New: NewRumApplicationResource},
        {Order: 481, New: NewOpenstackCloudOwnerRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 218, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleResource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyResource},
    })
}
