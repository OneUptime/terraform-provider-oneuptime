package shard02

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard02", []OrderedResource{
        {Order: 60, New: NewPipelineUserOwnerResource},
        {Order: 97, New: NewUserOverrideResource},
        {Order: 159, New: NewAlertEpisodeLabelRuleResource},
        {Order: 225, New: NewCephClusterOwnerRuleResource},
        {Order: 242, New: NewDomainResource},
        {Order: 266, New: NewRunbookResource},
        {Order: 325, New: NewAiAgentResource},
        {Order: 329, New: NewAiConversationResource},
        {Order: 366, New: NewVcenterFeedResource},
        {Order: 390, New: NewNetworkSiteResource},
        {Order: 435, New: NewHostUserOwnerResource},
        {Order: 492, New: NewVcenterFeedLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 366, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedResource, NewLegacy: NewVcenterFeedLegacyResource},
    })
}
