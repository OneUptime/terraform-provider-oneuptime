package shard24

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard24", []OrderedResource{
        {Order: 13, New: NewLogSavedViewResource},
        {Order: 25, New: NewSecurityEventConnectionResource},
        {Order: 61, New: NewPipelineTeamOwnerResource},
        {Order: 92, New: NewOnCallPolicyCustomFieldResource},
        {Order: 111, New: NewIncidentStateTimelineResource},
        {Order: 132, New: NewFormOidcResource},
        {Order: 211, New: NewHostLabelRuleResource},
        {Order: 258, New: NewStatusPagePrivateUserResource},
        {Order: 259, New: NewStatusPageHistoryChartBarColorResource},
        {Order: 350, New: NewDashboardPrivateUserResource},
        {Order: 389, New: NewNetworkDeviceAutoImportRuleResource},
        {Order: 401, New: NewNetworkEndpointResource},
        {Order: 409, New: NewAddressNameResource},
        {Order: 442, New: NewHostTeamOwnerResource},
        {Order: 444, New: NewCollectorConfigResource},
        {Order: 457, New: NewCloudCostReportResource},
        {Order: 461, New: NewCloudResourceResource},
    }, nil)
}
