package shard00

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard00", []OrderedResource{
        {Order: 57, New: NewTableUserOwnerResource},
        {Order: 69, New: NewAutomaticResponsePolicyResource},
        {Order: 128, New: NewFormResource},
        {Order: 151, New: NewAlertOnCallRuleResource},
        {Order: 167, New: NewIncidentEpisodeUserOwnerResource},
        {Order: 205, New: NewMonitorLabelRuleResource},
        {Order: 229, New: NewStorageArrayOwnerRuleResource},
        {Order: 232, New: NewXcpNgPoolLabelRuleResource},
        {Order: 287, New: NewMonitorTeamOwnerResource},
        {Order: 328, New: NewProbeTeamOwnerResource},
        {Order: 342, New: NewInventoryItemResource},
        {Order: 360, New: NewWorkspaceNotificationSummaryResource},
        {Order: 366, New: NewCephClusterFeedResource},
        {Order: 390, New: NewNetworkDeviceRoleResource},
        {Order: 391, New: NewNetworkAlertPolicyResource},
        {Order: 392, New: NewSnmpCredentialProfileResource},
        {Order: 403, New: NewNetworkDeviceLinkResource},
        {Order: 434, New: NewXcpNgPoolTeamOwnerResource},
        {Order: 439, New: NewHostResource},
        {Order: 453, New: NewRequiredTagResource},
        {Order: 495, New: NewProbeTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 328, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerResource, NewLegacy: NewProbeTeamOwnerLegacyResource},
    })
}
