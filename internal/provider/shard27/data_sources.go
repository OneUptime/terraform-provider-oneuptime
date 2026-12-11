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
        {Order: 305, New: NewWorkflowUserOwnerDataSource},
        {Order: 314, New: NewPostmortemRuleDataSource},
        {Order: 427, New: NewPodmanHostFeedDataSource},
        {Order: 511, New: NewCloudAccountDataSource},
        {Order: 515, New: NewCloudCostViewDataSource},
        {Order: 541, New: NewQueueTeamOwnerDataSource},
    }, nil)
}
