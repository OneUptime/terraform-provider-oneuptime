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
        {Order: 126, New: NewPostmortemCommentResource},
        {Order: 161, New: NewAlertEpisodeLabelRuleResource},
        {Order: 227, New: NewCephClusterOwnerRuleResource},
        {Order: 245, New: NewDomainResource},
        {Order: 269, New: NewRunbookResource},
        {Order: 328, New: NewAiAgentResource},
        {Order: 332, New: NewAiConversationResource},
        {Order: 370, New: NewVcenterFeedResource},
        {Order: 394, New: NewNetworkSiteResource},
        {Order: 439, New: NewHostUserOwnerResource},
        {Order: 497, New: NewVcenterFeedLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 370, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedResource, NewLegacy: NewVcenterFeedLegacyResource},
    })
}
