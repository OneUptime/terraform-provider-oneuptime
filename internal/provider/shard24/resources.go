package shard24

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard24", []OrderedResource{
        {Order: 55, New: NewCloudCostReportResource},
        {Order: 60, New: NewCloudResourceResource},
        {Order: 78, New: NewDashboardPrivateUserResource},
        {Order: 91, New: NewPipelineTeamOwnerResource},
        {Order: 135, New: NewFormOidcResource},
        {Order: 141, New: NewCollectorConfigResource},
        {Order: 144, New: NewHostLabelRuleResource},
        {Order: 146, New: NewHostTeamOwnerResource},
        {Order: 191, New: NewIncidentStateTimelineResource},
        {Order: 228, New: NewLogSavedViewResource},
        {Order: 255, New: NewAddressNameResource},
        {Order: 258, New: NewNetworkDeviceAutoImportRuleResource},
        {Order: 270, New: NewNetworkEndpointResource},
        {Order: 281, New: NewOnCallPolicyCustomFieldResource},
        {Order: 375, New: NewSecurityEventConnectionResource},
        {Order: 416, New: NewStatusPageHistoryChartBarColorResource},
        {Order: 424, New: NewStatusPagePrivateUserResource},
    }, nil)
}
