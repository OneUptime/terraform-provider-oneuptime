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
        {Order: 327, New: NewCodeRepositoryResource},
        {Order: 332, New: NewAiAgentUserOwnerResource},
        {Order: 341, New: NewDsymFileResource},
        {Order: 363, New: NewKubernetesClusterFeedResource},
        {Order: 398, New: NewNetworkSiteUserOwnerResource},
        {Order: 405, New: NewNetworkTopologySuppressionResource},
        {Order: 415, New: NewOpenstackCloudResource},
        {Order: 460, New: NewCloudResourceTeamOwnerResource},
        {Order: 462, New: NewCloudResourceLabelRuleResource},
        {Order: 489, New: NewVcenterOwnerRuleLegacyResource},
        {Order: 497, New: NewDsymFileLegacyResource},
        {Order: 500, New: NewOpenstackCloudLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 233, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleResource, NewLegacy: NewVcenterOwnerRuleLegacyResource},
        {Order: 341, Name: "dsym_file", LegacyName: "d_sym", New: NewDsymFileResource, NewLegacy: NewDsymFileLegacyResource},
        {Order: 415, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudResource, NewLegacy: NewOpenstackCloudLegacyResource},
    })
}
