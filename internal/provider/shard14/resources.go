package shard14

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard14", []OrderedResource{
        {Order: 58, New: NewTableTeamOwnerResource},
        {Order: 85, New: NewTraceRecordingRuleResource},
        {Order: 90, New: NewStatusPageResource},
        {Order: 98, New: NewIncomingCallPolicyResource},
        {Order: 168, New: NewIncidentEpisodeTeamOwnerResource},
        {Order: 189, New: NewScheduledMaintenanceMeasurementResource},
        {Order: 196, New: NewSloMonitorRuleResource},
        {Order: 236, New: NewVmwareHealthSettingResource},
        {Order: 239, New: NewRunbookLabelRuleResource},
        {Order: 261, New: NewScheduledMaintenanceEventResource},
        {Order: 348, New: NewDashboardResource},
        {Order: 362, New: NewOnCallUserGroupResource},
        {Order: 421, New: NewProxmoxClusterUserOwnerResource},
        {Order: 441, New: NewHostCredentialProfileResource},
        {Order: 482, New: NewRumApplicationOwnerRuleResource},
        {Order: 493, New: NewVmwareHealthSettingLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 236, Name: "vmware_health_setting", LegacyName: "v_mware_health_setting", New: NewVmwareHealthSettingResource, NewLegacy: NewVmwareHealthSettingLegacyResource},
    })
}
