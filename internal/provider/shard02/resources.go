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
        {Order: 243, New: NewDomainResource},
        {Order: 267, New: NewRunbookResource},
        {Order: 326, New: NewAiAgentResource},
        {Order: 330, New: NewAiConversationResource},
        {Order: 368, New: NewVcenterFeedResource},
        {Order: 392, New: NewNetworkSiteResource},
        {Order: 437, New: NewHostUserOwnerResource},
        {Order: 495, New: NewVcenterFeedLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 368, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedResource, NewLegacy: NewVcenterFeedLegacyResource},
    })
}
