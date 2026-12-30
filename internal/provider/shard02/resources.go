package shard02

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard02", []OrderedResource{
        {Order: 0, New: NewAiAgentResource},
        {Order: 4, New: NewAiConversationResource},
        {Order: 11, New: NewAlertEpisodeLabelRuleResource},
        {Order: 47, New: NewCephClusterOwnerRuleResource},
        {Order: 92, New: NewPipelineUserOwnerResource},
        {Order: 129, New: NewDomainResource},
        {Order: 138, New: NewHolidayResource},
        {Order: 147, New: NewHostUserOwnerResource},
        {Order: 179, New: NewPostmortemCommentResource},
        {Order: 271, New: NewNetworkSiteResource},
        {Order: 297, New: NewUserOverrideResource},
        {Order: 333, New: NewRunbookResource},
        {Order: 463, New: NewVcenterFeedResource},
        {Order: 507, New: NewVcenterFeedLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 463, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedResource, NewLegacy: NewVcenterFeedLegacyResource},
    })
}
