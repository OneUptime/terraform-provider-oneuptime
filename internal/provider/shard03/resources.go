package shard03

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard03", []OrderedResource{
        {Order: 34, New: NewSecurityCaseNoteTemplateResource},
        {Order: 56, New: NewDataIssueReportResource},
        {Order: 96, New: NewOnCallDutyExecutionLogResource},
        {Order: 190, New: NewIncidentSlaResource},
        {Order: 228, New: NewCephClusterLabelRuleResource},
        {Order: 290, New: NewScheduledMaintenanceUserOwnerResource},
        {Order: 296, New: NewScheduledMaintenanceNoteTemplateResource},
        {Order: 301, New: NewMonitorGroupResourceResource},
        {Order: 408, New: NewDockerHostUserOwnerResource},
        {Order: 428, New: NewStorageArrayResource},
        {Order: 471, New: NewQueueUserOwnerResource},
    }, nil)
}
