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
        {Order: 134, New: NewAlertCustomFieldResource},
        {Order: 156, New: NewAlertEpisodeOnCallRuleOwningTeamResource},
        {Order: 162, New: NewIncidentAlertResource},
        {Order: 235, New: NewRunbookOwnerRuleResource},
        {Order: 253, New: NewStatusPageFooterLinkResource},
        {Order: 271, New: NewRunbookRuleResource},
        {Order: 284, New: NewMonitorProbeResource},
        {Order: 366, New: NewProxmoxClusterFeedResource},
        {Order: 376, New: NewKubernetesClusterTeamOwnerResource},
        {Order: 434, New: NewVcenterUserOwnerResource},
        {Order: 453, New: NewOffHoursScheduleResource},
        {Order: 505, New: NewVcenterUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 434, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerResource, NewLegacy: NewVcenterUserOwnerLegacyResource},
    })
}
