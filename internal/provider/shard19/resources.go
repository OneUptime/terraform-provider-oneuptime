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
        {Order: 129, New: NewFormDomainResource},
        {Order: 138, New: NewAlertInternalNoteResource},
        {Order: 144, New: NewAlertEpisodeMemberResource},
        {Order: 198, New: NewSloOwnerRuleResource},
        {Order: 218, New: NewKubernetesClusterLabelRuleResource},
        {Order: 236, New: NewVmwareHealthRuleOverrideResource},
        {Order: 253, New: NewSubscriberNotificationTemplateResource},
        {Order: 323, New: NewProjectUserProfileResource},
        {Order: 365, New: NewDockerSwarmClusterFeedResource},
        {Order: 376, New: NewServiceAiNoteResource},
        {Order: 436, New: NewVcenterResource},
        {Order: 467, New: NewDatabaseTeamOwnerResource},
        {Order: 492, New: NewVmwareHealthRuleOverrideLegacyResource},
        {Order: 507, New: NewVcenterLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 236, Name: "vmware_health_rule_override", LegacyName: "v_mware_health_rule_override", New: NewVmwareHealthRuleOverrideResource, NewLegacy: NewVmwareHealthRuleOverrideLegacyResource},
        {Order: 436, Name: "vcenter", LegacyName: "v_center", New: NewVcenterResource, NewLegacy: NewVcenterLegacyResource},
    })
}
