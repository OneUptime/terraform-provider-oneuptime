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
        {Order: 126, New: NewFormResource},
        {Order: 149, New: NewAlertOnCallRuleResource},
        {Order: 165, New: NewIncidentEpisodeUserOwnerResource},
        {Order: 203, New: NewMonitorLabelRuleResource},
        {Order: 227, New: NewStorageArrayOwnerRuleResource},
        {Order: 230, New: NewXcpNgPoolLabelRuleResource},
        {Order: 284, New: NewMonitorTeamOwnerResource},
        {Order: 323, New: NewProbeTeamOwnerResource},
        {Order: 337, New: NewInventoryItemResource},
        {Order: 354, New: NewWorkspaceNotificationSummaryResource},
        {Order: 360, New: NewCephClusterFeedResource},
        {Order: 384, New: NewNetworkDeviceRoleResource},
        {Order: 385, New: NewNetworkAlertPolicyResource},
        {Order: 386, New: NewSnmpCredentialProfileResource},
        {Order: 397, New: NewNetworkDeviceLinkResource},
        {Order: 428, New: NewXcpNgPoolTeamOwnerResource},
        {Order: 433, New: NewHostResource},
        {Order: 447, New: NewRequiredTagResource},
        {Order: 488, New: NewProbeTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 323, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerResource, NewLegacy: NewProbeTeamOwnerLegacyResource},
    })
}
