package shard20

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard20", []OrderedResource{
        {Order: 6, New: NewAlertResource},
        {Order: 17, New: NewAlertEpisodeUserOwnerResource},
        {Order: 24, New: NewAlertLabelRuleResource},
        {Order: 69, New: NewCustomRolePermissionResource},
        {Order: 102, New: NewDataStoreResource},
        {Order: 104, New: NewDataStoreLabelRuleResource},
        {Order: 127, New: NewDockerSwarmClusterTeamOwnerResource},
        {Order: 172, New: NewIncidentOnCallRuleResource},
        {Order: 196, New: NewIncomingCallLogItemResource},
        {Order: 226, New: NewLogPipelineProcessorResource},
        {Order: 292, New: NewOnCallScheduleLabelRuleResource},
        {Order: 360, New: NewScheduledMaintenanceTemplateTeamOwnerResource},
        {Order: 372, New: NewSecurityCaseStatusResource},
        {Order: 395, New: NewServiceLevelObjectiveResource},
        {Order: 404, New: NewServiceOwnerRuleResource},
        {Order: 441, New: NewTeamCustomRoleResource},
    }, nil)
}
