package shard03

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard03", []OrderedResource{
        {Order: 46, New: NewCephClusterLabelRuleResource},
        {Order: 88, New: NewDataIssueReportResource},
        {Order: 122, New: NewDockerHostUserOwnerResource},
        {Order: 188, New: NewIncidentSlaResource},
        {Order: 234, New: NewQueueUserOwnerResource},
        {Order: 245, New: NewMonitorGroupResourceResource},
        {Order: 286, New: NewOnCallDutyExecutionLogResource},
        {Order: 350, New: NewScheduledMaintenanceNoteTemplateResource},
        {Order: 353, New: NewScheduledMaintenanceUserOwnerResource},
        {Order: 369, New: NewSecurityCaseNoteTemplateResource},
        {Order: 431, New: NewStorageArrayResource},
    }, nil)
}
