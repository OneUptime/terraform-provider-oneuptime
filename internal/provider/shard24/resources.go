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
        {Order: 255, New: NewStatusPagePrivateUserResource},
        {Order: 256, New: NewStatusPageHistoryChartBarColorResource},
        {Order: 345, New: NewDashboardPrivateUserResource},
        {Order: 384, New: NewNetworkDeviceAutoImportRuleResource},
        {Order: 396, New: NewNetworkEndpointResource},
        {Order: 404, New: NewAddressNameResource},
        {Order: 436, New: NewHostTeamOwnerResource},
        {Order: 438, New: NewCollectorConfigResource},
        {Order: 451, New: NewCloudCostReportResource},
        {Order: 455, New: NewCloudResourceResource},
    }, nil)
}
