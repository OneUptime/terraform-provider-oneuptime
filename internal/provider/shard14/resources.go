package shard14

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard14", []OrderedResource{
        {Order: 70, New: NewDashboardResource},
        {Order: 84, New: NewTableTeamOwnerResource},
        {Order: 142, New: NewHostCredentialProfileResource},
        {Order: 159, New: NewIncidentEpisodeTeamOwnerResource},
        {Order: 197, New: NewIncomingCallPolicyResource},
        {Order: 324, New: NewProxmoxClusterUserOwnerResource},
        {Order: 329, New: NewRumApplicationOwnerRuleResource},
        {Order: 335, New: NewRunbookLabelRuleResource},
        {Order: 344, New: NewScheduledMaintenanceEventResource},
        {Order: 349, New: NewScheduledMaintenanceMeasurementResource},
        {Order: 400, New: NewSloMonitorRuleResource},
        {Order: 408, New: NewStatusPageResource},
        {Order: 456, New: NewTraceRecordingRuleResource},
        {Order: 461, New: NewVmwareHealthSettingResource},
        {Order: 477, New: NewOnCallUserGroupResource},
        {Order: 505, New: NewVmwareHealthSettingLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 461, Name: "vmware_health_setting", LegacyName: "v_mware_health_setting", New: NewVmwareHealthSettingResource, NewLegacy: NewVmwareHealthSettingLegacyResource},
    })
}
