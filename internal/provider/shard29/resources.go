package shard29

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard29", []OrderedResource{
        {Order: 28, New: NewAlertOnCallRuleOwningTeamResource},
        {Order: 41, New: NewAuditLogExportResource},
        {Order: 119, New: NewDockerHostLabelRuleResource},
        {Order: 227, New: NewLogRecordingRuleResource},
        {Order: 231, New: NewQueueLabelRuleResource},
        {Order: 254, New: NewMonitorTemplateResource},
        {Order: 307, New: NewPacketCaptureResource},
        {Order: 348, New: NewScheduledMaintenanceLabelRuleResource},
        {Order: 410, New: NewStatusPageAnnouncementTemplateResource},
        {Order: 443, New: NewTeamMemberCustomFieldResource},
        {Order: 472, New: NewWorkflowUserOwnerResource},
    }, nil)
}
