package shard27

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard27", []OrderedResource{
        {Order: 7, New: NewAlertCustomFieldResource},
        {Order: 14, New: NewAlertEpisodeOnCallRuleOwningTeamResource},
        {Order: 39, New: NewApiKeyCustomRoleResource},
        {Order: 58, New: NewOffHoursScheduleResource},
        {Order: 149, New: NewIncidentAlertResource},
        {Order: 186, New: NewIncidentRoleResource},
        {Order: 217, New: NewKubernetesClusterTeamOwnerResource},
        {Order: 250, New: NewMonitorProbeResource},
        {Order: 251, New: NewMonitorSecretResource},
        {Order: 320, New: NewProxmoxClusterFeedResource},
        {Order: 336, New: NewRunbookOwnerRuleResource},
        {Order: 339, New: NewRunbookRuleResource},
        {Order: 383, New: NewWatchlistResource},
        {Order: 413, New: NewStatusPageFooterLinkResource},
        {Order: 455, New: NewTracePipelineProcessorResource},
        {Order: 467, New: NewVcenterUserOwnerResource},
        {Order: 511, New: NewVcenterUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 467, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerResource, NewLegacy: NewVcenterUserOwnerLegacyResource},
    })
}
