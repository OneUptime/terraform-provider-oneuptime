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
        {Order: 147, New: NewAlertEpisodeTeamOwnerResource},
        {Order: 153, New: NewAlertIncidentRuleResource},
        {Order: 208, New: NewStatusPageMonitorRuleResource},
        {Order: 216, New: NewPodmanHostLabelRuleResource},
        {Order: 461, New: NewCloudResourceUserOwnerResource},
        {Order: 470, New: NewDatabaseOwnerRuleResource},
    }, nil)
}
