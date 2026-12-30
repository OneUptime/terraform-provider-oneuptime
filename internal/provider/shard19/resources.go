package shard19

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard19", []OrderedResource{
        {Order: 12, New: NewAlertEpisodeMemberResource},
        {Order: 23, New: NewAlertInternalNoteResource},
        {Order: 113, New: NewDatabaseTeamOwnerResource},
        {Order: 124, New: NewDockerSwarmClusterFeedResource},
        {Order: 134, New: NewFormDomainResource},
        {Order: 215, New: NewKubernetesClusterLabelRuleResource},
        {Order: 236, New: NewMetricRecordingRuleResource},
        {Order: 318, New: NewProjectUserProfileResource},
        {Order: 391, New: NewServiceAiNoteResource},
        {Order: 401, New: NewSloOwnerRuleResource},
        {Order: 429, New: NewSubscriberNotificationTemplateResource},
        {Order: 457, New: NewTraceSavedViewResource},
        {Order: 460, New: NewVmwareHealthRuleOverrideResource},
        {Order: 462, New: NewVcenterResource},
        {Order: 504, New: NewVmwareHealthRuleOverrideLegacyResource},
        {Order: 506, New: NewVcenterLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 460, Name: "vmware_health_rule_override", LegacyName: "v_mware_health_rule_override", New: NewVmwareHealthRuleOverrideResource, NewLegacy: NewVmwareHealthRuleOverrideLegacyResource},
        {Order: 462, Name: "vcenter", LegacyName: "v_center", New: NewVcenterResource, NewLegacy: NewVcenterLegacyResource},
    })
}
