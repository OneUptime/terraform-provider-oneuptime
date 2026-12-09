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
        {Order: 230, New: NewStorageArrayOwnerRuleResource},
        {Order: 233, New: NewXcpNgPoolLabelRuleResource},
        {Order: 288, New: NewMonitorTeamOwnerResource},
        {Order: 329, New: NewProbeTeamOwnerResource},
        {Order: 343, New: NewInventoryItemResource},
        {Order: 361, New: NewWorkspaceNotificationSummaryResource},
        {Order: 367, New: NewCephClusterFeedResource},
        {Order: 391, New: NewNetworkDeviceRoleResource},
        {Order: 392, New: NewNetworkAlertPolicyResource},
        {Order: 393, New: NewSnmpCredentialProfileResource},
        {Order: 404, New: NewNetworkDeviceLinkResource},
        {Order: 435, New: NewXcpNgPoolTeamOwnerResource},
        {Order: 440, New: NewHostResource},
        {Order: 454, New: NewRequiredTagResource},
        {Order: 496, New: NewProbeTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 329, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerResource, NewLegacy: NewProbeTeamOwnerLegacyResource},
    })
}
