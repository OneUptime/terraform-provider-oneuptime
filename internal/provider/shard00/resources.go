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
        {Order: 326, New: NewProbeTeamOwnerResource},
        {Order: 340, New: NewInventoryItemResource},
        {Order: 358, New: NewWorkspaceNotificationSummaryResource},
        {Order: 364, New: NewCephClusterFeedResource},
        {Order: 388, New: NewNetworkDeviceRoleResource},
        {Order: 389, New: NewNetworkAlertPolicyResource},
        {Order: 390, New: NewSnmpCredentialProfileResource},
        {Order: 401, New: NewNetworkDeviceLinkResource},
        {Order: 432, New: NewXcpNgPoolTeamOwnerResource},
        {Order: 437, New: NewHostResource},
        {Order: 451, New: NewRequiredTagResource},
        {Order: 493, New: NewProbeTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 326, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerResource, NewLegacy: NewProbeTeamOwnerLegacyResource},
    })
}
