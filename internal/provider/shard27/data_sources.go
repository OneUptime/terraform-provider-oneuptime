package shard27

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard27", []OrderedDataSource{
        {Order: 2, New: NewProjectDataSource},
        {Order: 33, New: NewSecurityCaseTaskDataSource},
        {Order: 54, New: NewDataFlowDataSource},
        {Order: 102, New: NewLogScrubRuleDataSource},
        {Order: 134, New: NewMonitorStatusDataSource},
        {Order: 304, New: NewWorkflowUserOwnerDataSource},
        {Order: 313, New: NewPostmortemRuleDataSource},
        {Order: 424, New: NewPodmanHostFeedDataSource},
        {Order: 507, New: NewCloudAccountDataSource},
        {Order: 511, New: NewCloudCostViewDataSource},
        {Order: 537, New: NewQueueTeamOwnerDataSource},
    }, nil)
}
