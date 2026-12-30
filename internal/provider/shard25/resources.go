package shard25

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard25", []OrderedResource{
        {Order: 25, New: NewAlertMeasurementResource},
        {Order: 63, New: NewCloudResourceOwnerRuleResource},
        {Order: 207, New: NewIotDeviceCredentialResource},
        {Order: 211, New: NewIotFleetTeamOwnerResource},
        {Order: 225, New: NewLogPipelineResource},
        {Order: 264, New: NewNetworkDeviceNamingRuleResource},
        {Order: 277, New: NewNetworkSiteTypeResource},
        {Order: 280, New: NewOnCallPolicyResource},
        {Order: 317, New: NewProjectResource},
        {Order: 371, New: NewSecurityCasePullRequestResource},
        {Order: 386, New: NewServerlessFunctionLabelRuleResource},
        {Order: 411, New: NewStatusPageCustomFieldResource},
        {Order: 425, New: NewStatusPageResourceResource},
        {Order: 468, New: NewWorkflowResource},
        {Order: 487, New: NewIotDeviceCredentialLegacyResource},
        {Order: 491, New: NewIotFleetTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 207, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialResource, NewLegacy: NewIotDeviceCredentialLegacyResource},
        {Order: 211, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerResource, NewLegacy: NewIotFleetTeamOwnerLegacyResource},
    })
}
