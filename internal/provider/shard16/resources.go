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
        {Order: 234, New: NewVcenterOwnerRuleResource},
        {Order: 245, New: NewFileResource},
        {Order: 255, New: NewStatusPageSubscriberNotificationTemplateResource},
        {Order: 273, New: NewRunbookUserOwnerResource},
        {Order: 278, New: NewRunnerResource},
        {Order: 328, New: NewCodeRepositoryResource},
        {Order: 333, New: NewAiAgentUserOwnerResource},
        {Order: 342, New: NewDsymFileResource},
        {Order: 364, New: NewKubernetesClusterFeedResource},
        {Order: 399, New: NewNetworkSiteUserOwnerResource},
        {Order: 406, New: NewNetworkTopologySuppressionResource},
        {Order: 416, New: NewOpenstackCloudResource},
        {Order: 461, New: NewCloudResourceTeamOwnerResource},
        {Order: 463, New: NewCloudResourceLabelRuleResource},
        {Order: 490, New: NewVcenterOwnerRuleLegacyResource},
        {Order: 498, New: NewDsymFileLegacyResource},
        {Order: 501, New: NewOpenstackCloudLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 234, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleResource, NewLegacy: NewVcenterOwnerRuleLegacyResource},
        {Order: 342, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileResource, NewLegacy: NewDsymFileLegacyResource},
        {Order: 416, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudResource, NewLegacy: NewOpenstackCloudLegacyResource},
    })
}
