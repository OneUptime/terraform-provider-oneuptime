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
        {Order: 349, New: NewDashboardPrivateUserResource},
        {Order: 388, New: NewNetworkDeviceAutoImportRuleResource},
        {Order: 400, New: NewNetworkEndpointResource},
        {Order: 408, New: NewAddressNameResource},
        {Order: 440, New: NewHostTeamOwnerResource},
        {Order: 442, New: NewCollectorConfigResource},
        {Order: 455, New: NewCloudCostReportResource},
        {Order: 459, New: NewCloudResourceResource},
    }, nil)
}
