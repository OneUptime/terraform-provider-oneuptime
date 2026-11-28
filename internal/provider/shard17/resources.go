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
        {Order: 244, New: NewStatusPageDomainResource},
        {Order: 256, New: NewScheduledMaintenanceStateResource},
        {Order: 259, New: NewScheduledEventPublicNoteResource},
        {Order: 282, New: NewStatusPageScimResource},
        {Order: 342, New: NewDashboardDomainResource},
        {Order: 351, New: NewVideoCallConnectionResource},
        {Order: 363, New: NewPodmanHostFeedResource},
        {Order: 371, New: NewMetricTypeResource},
        {Order: 388, New: NewNetworkDeviceDiagnosticResource},
        {Order: 423, New: NewCephClusterUserOwnerResource},
        {Order: 438, New: NewServerlessFunctionTeamOwnerResource},
        {Order: 470, New: NewRumApplicationResource},
        {Order: 479, New: NewOpenstackCloudOwnerRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 218, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleResource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyResource},
    })
}
