package shard00

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard00", []OrderedResource{
        {Order: 27, New: NewAlertOnCallRuleResource},
        {Order: 45, New: NewCephClusterFeedResource},
        {Order: 59, New: NewRequiredTagResource},
        {Order: 85, New: NewTableUserOwnerResource},
        {Order: 133, New: NewFormResource},
        {Order: 140, New: NewHostResource},
        {Order: 160, New: NewIncidentEpisodeUserOwnerResource},
        {Order: 204, New: NewInventoryItemResource},
        {Order: 246, New: NewMonitorLabelRuleResource},
        {Order: 248, New: NewMonitorTeamOwnerResource},
        {Order: 256, New: NewNetworkAlertPolicyResource},
        {Order: 262, New: NewNetworkDeviceLinkResource},
        {Order: 269, New: NewNetworkDeviceRoleResource},
        {Order: 278, New: NewSnmpCredentialProfileResource},
        {Order: 315, New: NewProbeTeamOwnerResource},
        {Order: 361, New: NewAutomaticResponsePolicyResource},
        {Order: 434, New: NewStorageArrayOwnerRuleResource},
        {Order: 476, New: NewWorkspaceNotificationSummaryResource},
        {Order: 480, New: NewXcpNgPoolLabelRuleResource},
        {Order: 482, New: NewXcpNgPoolTeamOwnerResource},
        {Order: 502, New: NewProbeTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 315, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerResource, NewLegacy: NewProbeTeamOwnerLegacyResource},
    })
}
