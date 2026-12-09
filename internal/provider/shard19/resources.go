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
        {Order: 219, New: NewKubernetesClusterLabelRuleResource},
        {Order: 237, New: NewVmwareHealthRuleOverrideResource},
        {Order: 254, New: NewSubscriberNotificationTemplateResource},
        {Order: 324, New: NewProjectUserProfileResource},
        {Order: 366, New: NewDockerSwarmClusterFeedResource},
        {Order: 377, New: NewServiceAiNoteResource},
        {Order: 437, New: NewVcenterResource},
        {Order: 468, New: NewDatabaseTeamOwnerResource},
        {Order: 493, New: NewVmwareHealthRuleOverrideLegacyResource},
        {Order: 508, New: NewVcenterLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 237, Name: "vmware_health_rule_override", LegacyName: "v_mware_health_rule_override", New: NewVmwareHealthRuleOverrideResource, NewLegacy: NewVmwareHealthRuleOverrideLegacyResource},
        {Order: 437, Name: "vcenter", LegacyName: "v_center", New: NewVcenterResource, NewLegacy: NewVcenterLegacyResource},
    })
}
