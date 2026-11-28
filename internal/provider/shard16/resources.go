package shard16

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard16", []OrderedResource{
        {Order: 3, New: NewTeamCustomFieldResource},
        {Order: 10, New: NewTeamComplianceSettingResource},
        {Order: 71, New: NewSecurityEventDestinationResource},
        {Order: 74, New: NewSecurityTelemetrySourceResource},
        {Order: 108, New: NewIncidentResource},
        {Order: 122, New: NewIncidentNoteTemplateResource},
        {Order: 231, New: NewVcenterOwnerRuleResource},
        {Order: 241, New: NewFileResource},
        {Order: 251, New: NewStatusPageSubscriberNotificationTemplateResource},
        {Order: 269, New: NewRunbookUserOwnerResource},
        {Order: 274, New: NewRunnerResource},
        {Order: 322, New: NewCodeRepositoryResource},
        {Order: 327, New: NewAiAgentUserOwnerResource},
        {Order: 336, New: NewDsymFileResource},
        {Order: 357, New: NewKubernetesClusterFeedResource},
        {Order: 392, New: NewNetworkSiteUserOwnerResource},
        {Order: 399, New: NewNetworkTopologySuppressionResource},
        {Order: 409, New: NewOpenstackCloudResource},
        {Order: 454, New: NewCloudResourceTeamOwnerResource},
        {Order: 456, New: NewCloudResourceLabelRuleResource},
        {Order: 483, New: NewVcenterOwnerRuleLegacyResource},
        {Order: 490, New: NewDsymFileLegacyResource},
        {Order: 493, New: NewOpenstackCloudLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 231, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleResource, NewLegacy: NewVcenterOwnerRuleLegacyResource},
        {Order: 336, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileResource, NewLegacy: NewDsymFileLegacyResource},
        {Order: 409, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudResource, NewLegacy: NewOpenstackCloudLegacyResource},
    })
}
