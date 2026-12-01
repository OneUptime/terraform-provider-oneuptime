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
        {Order: 285, New: NewMonitorTeamOwnerResource},
        {Order: 324, New: NewProbeTeamOwnerResource},
        {Order: 338, New: NewInventoryItemResource},
        {Order: 356, New: NewWorkspaceNotificationSummaryResource},
        {Order: 362, New: NewCephClusterFeedResource},
        {Order: 386, New: NewNetworkDeviceRoleResource},
        {Order: 387, New: NewNetworkAlertPolicyResource},
        {Order: 388, New: NewSnmpCredentialProfileResource},
        {Order: 399, New: NewNetworkDeviceLinkResource},
        {Order: 430, New: NewXcpNgPoolTeamOwnerResource},
        {Order: 435, New: NewHostResource},
        {Order: 449, New: NewRequiredTagResource},
        {Order: 491, New: NewProbeTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 324, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerResource, NewLegacy: NewProbeTeamOwnerLegacyResource},
    })
}
