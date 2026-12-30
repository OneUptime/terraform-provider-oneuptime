package shard08

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard08", []OrderedResource{
        {Order: 18, New: NewAlertEpisodePrivacyRuleResource},
        {Order: 110, New: NewDatabaseFeedResource},
        {Order: 120, New: NewDockerHostOwnerRuleResource},
        {Order: 168, New: NewIncidentLabelRuleResource},
        {Order: 176, New: NewIncidentTeamOwnerResource},
        {Order: 232, New: NewQueueOwnerRuleResource},
        {Order: 239, New: NewMonitorResource},
        {Order: 253, New: NewMonitorStatusEventResource},
        {Order: 303, New: NewOpenstackCloudLabelRuleResource},
        {Order: 305, New: NewOpenstackCloudTeamOwnerResource},
        {Order: 314, New: NewProbeResource},
        {Order: 342, New: NewRunnerTeamOwnerResource},
        {Order: 351, New: NewScheduledMaintenanceOwnerRuleResource},
        {Order: 364, New: NewBlocklistFeedResource},
        {Order: 409, New: NewStatusPageAnnouncementResource},
        {Order: 449, New: NewTelemetryIngestionKeyResource},
        {Order: 473, New: NewWorkflowVariableResource},
        {Order: 478, New: NewXcpNgPoolResource},
        {Order: 498, New: NewOpenstackCloudLabelRuleLegacyResource},
        {Order: 500, New: NewOpenstackCloudTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 303, Name: "openstack_cloud_label_rule", LegacyName: "open_stack_cloud_label_rule", New: NewOpenstackCloudLabelRuleResource, NewLegacy: NewOpenstackCloudLabelRuleLegacyResource},
        {Order: 305, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerResource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyResource},
    })
}
