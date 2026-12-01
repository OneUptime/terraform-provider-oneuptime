package shard10

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard10", []OrderedResource{
        {Order: 14, New: NewMetricSavedViewResource},
        {Order: 26, New: NewThreatIntelFeedResource},
        {Order: 49, New: NewDataSecuritySettingResource},
        {Order: 55, New: NewDataReconciliationResource},
        {Order: 145, New: NewAlertEpisodeTeamOwnerResource},
        {Order: 151, New: NewAlertIncidentRuleResource},
        {Order: 206, New: NewStatusPageMonitorRuleResource},
        {Order: 214, New: NewPodmanHostLabelRuleResource},
        {Order: 457, New: NewCloudResourceUserOwnerResource},
        {Order: 466, New: NewDatabaseOwnerRuleResource},
    }, nil)
}
