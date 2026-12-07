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
        {Order: 134, New: NewAlertResource},
        {Order: 146, New: NewAlertEpisodeUserOwnerResource},
        {Order: 156, New: NewAlertLabelRuleResource},
        {Order: 173, New: NewIncidentOnCallRuleResource},
        {Order: 191, New: NewServiceLevelObjectiveResource},
        {Order: 211, New: NewServiceOwnerRuleResource},
        {Order: 294, New: NewScheduledMaintenanceTemplateTeamOwnerResource},
        {Order: 315, New: NewOnCallScheduleLabelRuleResource},
        {Order: 419, New: NewDockerSwarmClusterTeamOwnerResource},
    }, nil)
}
