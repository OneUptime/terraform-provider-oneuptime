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
        {Order: 188, New: NewAlertMeasurementResource},
        {Order: 249, New: NewStatusPageCustomFieldResource},
        {Order: 250, New: NewStatusPageResourceResource},
        {Order: 266, New: NewWorkflowResource},
        {Order: 400, New: NewNetworkSiteTypeResource},
        {Order: 408, New: NewNetworkDeviceNamingRuleResource},
        {Order: 425, New: NewIotFleetTeamOwnerResource},
        {Order: 427, New: NewIotDeviceCredentialResource},
        {Order: 447, New: NewServerlessFunctionLabelRuleResource},
        {Order: 464, New: NewCloudResourceOwnerRuleResource},
        {Order: 505, New: NewIotFleetTeamOwnerLegacyResource},
        {Order: 507, New: NewIotDeviceCredentialLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 425, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerResource, NewLegacy: NewIotFleetTeamOwnerLegacyResource},
        {Order: 427, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialResource, NewLegacy: NewIotDeviceCredentialLegacyResource},
    })
}
