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
        {Order: 188, New: NewIncidentSlaResource},
        {Order: 226, New: NewCephClusterLabelRuleResource},
        {Order: 288, New: NewScheduledMaintenanceUserOwnerResource},
        {Order: 294, New: NewScheduledMaintenanceNoteTemplateResource},
        {Order: 299, New: NewMonitorGroupResourceResource},
        {Order: 406, New: NewDockerHostUserOwnerResource},
        {Order: 426, New: NewStorageArrayResource},
        {Order: 469, New: NewQueueUserOwnerResource},
    }, nil)
}
