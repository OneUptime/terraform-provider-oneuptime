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
        {Order: 166, New: NewIncidentEpisodeTeamOwnerResource},
        {Order: 187, New: NewScheduledMaintenanceMeasurementResource},
        {Order: 194, New: NewSloMonitorRuleResource},
        {Order: 233, New: NewVmwareHealthSettingResource},
        {Order: 236, New: NewRunbookLabelRuleResource},
        {Order: 258, New: NewScheduledMaintenanceEventResource},
        {Order: 343, New: NewDashboardResource},
        {Order: 357, New: NewOnCallUserGroupResource},
        {Order: 416, New: NewProxmoxClusterUserOwnerResource},
        {Order: 476, New: NewRumApplicationOwnerRuleResource},
        {Order: 487, New: NewVmwareHealthSettingLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 233, Name: "vmware_health_setting", LegacyName: "v_mware_health_setting", New: NewVmwareHealthSettingResource, NewLegacy: NewVmwareHealthSettingLegacyResource},
    })
}
