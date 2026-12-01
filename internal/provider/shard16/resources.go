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
        {Order: 242, New: NewFileResource},
        {Order: 252, New: NewStatusPageSubscriberNotificationTemplateResource},
        {Order: 270, New: NewRunbookUserOwnerResource},
        {Order: 275, New: NewRunnerResource},
        {Order: 323, New: NewCodeRepositoryResource},
        {Order: 328, New: NewAiAgentUserOwnerResource},
        {Order: 337, New: NewDsymFileResource},
        {Order: 359, New: NewKubernetesClusterFeedResource},
        {Order: 394, New: NewNetworkSiteUserOwnerResource},
        {Order: 401, New: NewNetworkTopologySuppressionResource},
        {Order: 411, New: NewOpenstackCloudResource},
        {Order: 456, New: NewCloudResourceTeamOwnerResource},
        {Order: 458, New: NewCloudResourceLabelRuleResource},
        {Order: 485, New: NewVcenterOwnerRuleLegacyResource},
        {Order: 493, New: NewDsymFileLegacyResource},
        {Order: 496, New: NewOpenstackCloudLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 231, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleResource, NewLegacy: NewVcenterOwnerRuleLegacyResource},
        {Order: 337, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileResource, NewLegacy: NewDsymFileLegacyResource},
        {Order: 411, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudResource, NewLegacy: NewOpenstackCloudLegacyResource},
    })
}
