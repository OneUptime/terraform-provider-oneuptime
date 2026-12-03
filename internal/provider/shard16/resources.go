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
        {Order: 233, New: NewVcenterOwnerRuleResource},
        {Order: 244, New: NewFileResource},
        {Order: 254, New: NewStatusPageSubscriberNotificationTemplateResource},
        {Order: 272, New: NewRunbookUserOwnerResource},
        {Order: 277, New: NewRunnerResource},
        {Order: 325, New: NewCodeRepositoryResource},
        {Order: 330, New: NewAiAgentUserOwnerResource},
        {Order: 339, New: NewDsymFileResource},
        {Order: 361, New: NewKubernetesClusterFeedResource},
        {Order: 396, New: NewNetworkSiteUserOwnerResource},
        {Order: 403, New: NewNetworkTopologySuppressionResource},
        {Order: 413, New: NewOpenstackCloudResource},
        {Order: 458, New: NewCloudResourceTeamOwnerResource},
        {Order: 460, New: NewCloudResourceLabelRuleResource},
        {Order: 487, New: NewVcenterOwnerRuleLegacyResource},
        {Order: 495, New: NewDsymFileLegacyResource},
        {Order: 498, New: NewOpenstackCloudLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 233, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleResource, NewLegacy: NewVcenterOwnerRuleLegacyResource},
        {Order: 339, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileResource, NewLegacy: NewDsymFileLegacyResource},
        {Order: 413, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudResource, NewLegacy: NewOpenstackCloudLegacyResource},
    })
}
