package shard10

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard10", []OrderedResource{
        {Order: 16, New: NewAlertEpisodeTeamOwnerResource},
        {Order: 22, New: NewAlertIncidentRuleResource},
        {Order: 65, New: NewCloudResourceUserOwnerResource},
        {Order: 94, New: NewDataReconciliationResource},
        {Order: 100, New: NewDataSecuritySettingResource},
        {Order: 112, New: NewDatabaseOwnerRuleResource},
        {Order: 237, New: NewMetricSavedViewResource},
        {Order: 310, New: NewPodmanHostLabelRuleResource},
        {Order: 419, New: NewStatusPageMonitorRuleResource},
        {Order: 452, New: NewThreatIntelFeedResource},
    }, nil)
}
