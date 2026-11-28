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
        {Order: 234, New: NewRunbookOwnerRuleResource},
        {Order: 252, New: NewStatusPageFooterLinkResource},
        {Order: 270, New: NewRunbookRuleResource},
        {Order: 283, New: NewMonitorProbeResource},
        {Order: 364, New: NewProxmoxClusterFeedResource},
        {Order: 374, New: NewKubernetesClusterTeamOwnerResource},
        {Order: 432, New: NewVcenterUserOwnerResource},
        {Order: 451, New: NewOffHoursScheduleResource},
        {Order: 502, New: NewVcenterUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 432, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerResource, NewLegacy: NewVcenterUserOwnerLegacyResource},
    })
}
