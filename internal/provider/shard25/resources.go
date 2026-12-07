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
        {Order: 248, New: NewStatusPageCustomFieldResource},
        {Order: 249, New: NewStatusPageResourceResource},
        {Order: 265, New: NewWorkflowResource},
        {Order: 399, New: NewNetworkSiteTypeResource},
        {Order: 407, New: NewNetworkDeviceNamingRuleResource},
        {Order: 424, New: NewIotFleetTeamOwnerResource},
        {Order: 426, New: NewIotDeviceCredentialResource},
        {Order: 446, New: NewServerlessFunctionLabelRuleResource},
        {Order: 463, New: NewCloudResourceOwnerRuleResource},
        {Order: 504, New: NewIotFleetTeamOwnerLegacyResource},
        {Order: 506, New: NewIotDeviceCredentialLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 424, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerResource, NewLegacy: NewIotFleetTeamOwnerLegacyResource},
        {Order: 426, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialResource, NewLegacy: NewIotDeviceCredentialLegacyResource},
    })
}
