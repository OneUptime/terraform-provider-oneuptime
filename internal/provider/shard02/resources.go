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
        {Order: 306, New: NewHolidayResource},
        {Order: 330, New: NewAiAgentResource},
        {Order: 334, New: NewAiConversationResource},
        {Order: 372, New: NewVcenterFeedResource},
        {Order: 396, New: NewNetworkSiteResource},
        {Order: 441, New: NewHostUserOwnerResource},
        {Order: 499, New: NewVcenterFeedLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 372, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedResource, NewLegacy: NewVcenterFeedLegacyResource},
    })
}
