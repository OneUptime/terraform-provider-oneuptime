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
        {Order: 229, New: NewCephClusterLabelRuleResource},
        {Order: 291, New: NewScheduledMaintenanceUserOwnerResource},
        {Order: 297, New: NewScheduledMaintenanceNoteTemplateResource},
        {Order: 302, New: NewMonitorGroupResourceResource},
        {Order: 411, New: NewDockerHostUserOwnerResource},
        {Order: 431, New: NewStorageArrayResource},
        {Order: 474, New: NewQueueUserOwnerResource},
    }, nil)
}
