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
        {Order: 250, New: NewSubscriberNotificationTemplateResource},
        {Order: 318, New: NewProjectUserProfileResource},
        {Order: 359, New: NewDockerSwarmClusterFeedResource},
        {Order: 370, New: NewServiceAiNoteResource},
        {Order: 430, New: NewVcenterResource},
        {Order: 461, New: NewDatabaseTeamOwnerResource},
        {Order: 500, New: NewVcenterLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 430, Name: "vcenter", LegacyName: "v_center", New: NewVcenterResource, NewLegacy: NewVcenterLegacyResource},
    })
}
