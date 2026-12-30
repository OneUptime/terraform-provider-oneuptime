package shard16

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard16", []OrderedResource{
        {Order: 2, New: NewAiAgentUserOwnerResource},
        {Order: 62, New: NewCloudResourceLabelRuleResource},
        {Order: 64, New: NewCloudResourceTeamOwnerResource},
        {Order: 67, New: NewCodeRepositoryResource},
        {Order: 132, New: NewFileResource},
        {Order: 148, New: NewIncidentResource},
        {Order: 171, New: NewIncidentNoteTemplateResource},
        {Order: 214, New: NewKubernetesClusterFeedResource},
        {Order: 275, New: NewNetworkSiteUserOwnerResource},
        {Order: 279, New: NewNetworkTopologySuppressionResource},
        {Order: 301, New: NewOpenstackCloudResource},
        {Order: 338, New: NewRunbookUserOwnerResource},
        {Order: 341, New: NewRunnerResource},
        {Order: 376, New: NewSecurityEventDestinationResource},
        {Order: 382, New: NewSecurityTelemetrySourceResource},
        {Order: 430, New: NewStatusPageSubscriberNotificationTemplateResource},
        {Order: 439, New: NewTeamComplianceSettingResource},
        {Order: 440, New: NewTeamCustomFieldResource},
        {Order: 447, New: NewDsymFileResource},
        {Order: 465, New: NewVcenterOwnerRuleResource},
        {Order: 496, New: NewOpenstackCloudLegacyResource},
        {Order: 503, New: NewDsymFileLegacyResource},
        {Order: 509, New: NewVcenterOwnerRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 301, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudResource, NewLegacy: NewOpenstackCloudLegacyResource},
        {Order: 447, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileResource, NewLegacy: NewDsymFileLegacyResource},
        {Order: 465, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleResource, NewLegacy: NewVcenterOwnerRuleLegacyResource},
    })
}
