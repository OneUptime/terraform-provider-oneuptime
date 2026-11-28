package shard20

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard20", []OrderedResource{
        {Order: 8, New: NewCustomRolePermissionResource},
        {Order: 9, New: NewTeamCustomRoleResource},
        {Order: 18, New: NewLogPipelineProcessorResource},
        {Order: 33, New: NewSecurityCaseStatusResource},
        {Order: 38, New: NewDataStoreResource},
        {Order: 43, New: NewDataStoreLabelRuleResource},
        {Order: 100, New: NewIncomingCallLogItemResource},
        {Order: 132, New: NewAlertResource},
        {Order: 144, New: NewAlertEpisodeUserOwnerResource},
        {Order: 154, New: NewAlertLabelRuleResource},
        {Order: 171, New: NewIncidentOnCallRuleResource},
        {Order: 189, New: NewServiceLevelObjectiveResource},
        {Order: 209, New: NewServiceOwnerRuleResource},
        {Order: 291, New: NewScheduledMaintenanceTemplateTeamOwnerResource},
        {Order: 310, New: NewOnCallScheduleLabelRuleResource},
        {Order: 413, New: NewDockerSwarmClusterTeamOwnerResource},
    }, nil)
}
