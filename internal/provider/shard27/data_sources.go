package shard27

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard27", []OrderedDataSource{
        {Order: 7, New: NewPostmortemRuleDataSource},
        {Order: 60, New: NewCloudAccountDataSource},
        {Order: 70, New: NewCloudCostViewDataSource},
        {Order: 123, New: NewDataFlowDataSource},
        {Order: 271, New: NewLogScrubRuleDataSource},
        {Order: 276, New: NewQueueTeamOwnerDataSource},
        {Order: 297, New: NewMonitorStatusDataSource},
        {Order: 357, New: NewPodmanHostFeedDataSource},
        {Order: 367, New: NewProjectDataSource},
        {Order: 432, New: NewSecurityCaseTaskDataSource},
        {Order: 552, New: NewWorkflowUserOwnerDataSource},
    }, nil)
}
