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
        {Order: 210, New: NewHostLabelRuleResource},
        {Order: 257, New: NewStatusPagePrivateUserResource},
        {Order: 258, New: NewStatusPageHistoryChartBarColorResource},
        {Order: 347, New: NewDashboardPrivateUserResource},
        {Order: 386, New: NewNetworkDeviceAutoImportRuleResource},
        {Order: 398, New: NewNetworkEndpointResource},
        {Order: 406, New: NewAddressNameResource},
        {Order: 438, New: NewHostTeamOwnerResource},
        {Order: 440, New: NewCollectorConfigResource},
        {Order: 453, New: NewCloudCostReportResource},
        {Order: 457, New: NewCloudResourceResource},
    }, nil)
}
