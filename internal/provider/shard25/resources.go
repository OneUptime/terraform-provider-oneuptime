package shard25

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard25", []OrderedResource{
        {Order: 1, New: NewProjectResource},
        {Order: 17, New: NewLogPipelineResource},
        {Order: 30, New: NewSecurityCasePullRequestResource},
        {Order: 91, New: NewOnCallPolicyResource},
        {Order: 186, New: NewAlertMeasurementResource},
        {Order: 245, New: NewStatusPageCustomFieldResource},
        {Order: 246, New: NewStatusPageResourceResource},
        {Order: 262, New: NewWorkflowResource},
        {Order: 393, New: NewNetworkSiteTypeResource},
        {Order: 401, New: NewNetworkDeviceNamingRuleResource},
        {Order: 418, New: NewIotFleetTeamOwnerResource},
        {Order: 420, New: NewIotDeviceCredentialResource},
        {Order: 440, New: NewServerlessFunctionLabelRuleResource},
        {Order: 457, New: NewCloudResourceOwnerRuleResource},
        {Order: 497, New: NewIotFleetTeamOwnerLegacyResource},
        {Order: 499, New: NewIotDeviceCredentialLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 418, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerResource, NewLegacy: NewIotFleetTeamOwnerLegacyResource},
        {Order: 420, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialResource, NewLegacy: NewIotDeviceCredentialLegacyResource},
    })
}
