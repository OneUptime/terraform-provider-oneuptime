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
        {Order: 228, New: NewCephClusterOwnerRuleResource},
        {Order: 246, New: NewDomainResource},
        {Order: 270, New: NewRunbookResource},
        {Order: 307, New: NewHolidayResource},
        {Order: 331, New: NewAiAgentResource},
        {Order: 335, New: NewAiConversationResource},
        {Order: 373, New: NewVcenterFeedResource},
        {Order: 397, New: NewNetworkSiteResource},
        {Order: 442, New: NewHostUserOwnerResource},
        {Order: 500, New: NewVcenterFeedLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 373, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedResource, NewLegacy: NewVcenterFeedLegacyResource},
    })
}
