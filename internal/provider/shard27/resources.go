package shard27

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard27", []OrderedResource{
        {Order: 22, New: NewWatchlistResource},
        {Order: 82, New: NewTracePipelineProcessorResource},
        {Order: 88, New: NewApiKeyCustomRoleResource},
        {Order: 102, New: NewMonitorSecretResource},
        {Order: 119, New: NewIncidentRoleResource},
        {Order: 136, New: NewAlertCustomFieldResource},
        {Order: 158, New: NewAlertEpisodeOnCallRuleOwningTeamResource},
        {Order: 164, New: NewIncidentAlertResource},
        {Order: 238, New: NewRunbookOwnerRuleResource},
        {Order: 256, New: NewStatusPageFooterLinkResource},
        {Order: 274, New: NewRunbookRuleResource},
        {Order: 287, New: NewMonitorProbeResource},
        {Order: 371, New: NewProxmoxClusterFeedResource},
        {Order: 381, New: NewKubernetesClusterTeamOwnerResource},
        {Order: 439, New: NewVcenterUserOwnerResource},
        {Order: 459, New: NewOffHoursScheduleResource},
        {Order: 511, New: NewVcenterUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 439, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerResource, NewLegacy: NewVcenterUserOwnerLegacyResource},
    })
}
