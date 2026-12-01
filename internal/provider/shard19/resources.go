package shard19

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard19", []OrderedResource{
        {Order: 15, New: NewTraceSavedViewResource},
        {Order: 80, New: NewMetricRecordingRuleResource},
        {Order: 127, New: NewFormDomainResource},
        {Order: 136, New: NewAlertInternalNoteResource},
        {Order: 142, New: NewAlertEpisodeMemberResource},
        {Order: 196, New: NewSloOwnerRuleResource},
        {Order: 216, New: NewKubernetesClusterLabelRuleResource},
        {Order: 234, New: NewVmwareHealthRuleOverrideResource},
        {Order: 251, New: NewSubscriberNotificationTemplateResource},
        {Order: 319, New: NewProjectUserProfileResource},
        {Order: 361, New: NewDockerSwarmClusterFeedResource},
        {Order: 372, New: NewServiceAiNoteResource},
        {Order: 432, New: NewVcenterResource},
        {Order: 463, New: NewDatabaseTeamOwnerResource},
        {Order: 488, New: NewVmwareHealthRuleOverrideLegacyResource},
        {Order: 503, New: NewVcenterLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 234, Name: "vmware_health_rule_override", LegacyName: "v_mware_health_rule_override", New: NewVmwareHealthRuleOverrideResource, NewLegacy: NewVmwareHealthRuleOverrideLegacyResource},
        {Order: 432, Name: "vcenter", LegacyName: "v_center", New: NewVcenterResource, NewLegacy: NewVcenterLegacyResource},
    })
}
