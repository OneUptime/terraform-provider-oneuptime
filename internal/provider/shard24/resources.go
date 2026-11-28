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
        {Order: 130, New: NewFormOidcResource},
        {Order: 208, New: NewHostLabelRuleResource},
        {Order: 254, New: NewStatusPagePrivateUserResource},
        {Order: 255, New: NewStatusPageHistoryChartBarColorResource},
        {Order: 343, New: NewDashboardPrivateUserResource},
        {Order: 382, New: NewNetworkDeviceAutoImportRuleResource},
        {Order: 394, New: NewNetworkEndpointResource},
        {Order: 402, New: NewAddressNameResource},
        {Order: 434, New: NewHostTeamOwnerResource},
        {Order: 436, New: NewCollectorConfigResource},
        {Order: 449, New: NewCloudCostReportResource},
        {Order: 453, New: NewCloudResourceResource},
    }, nil)
}
