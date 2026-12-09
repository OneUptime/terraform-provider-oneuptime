package shard08

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard08", []OrderedResource{
        {Order: 0, New: NewProbeResource},
        {Order: 68, New: NewBlocklistFeedResource},
        {Order: 101, New: NewMonitorResource},
        {Order: 117, New: NewIncidentTeamOwnerResource},
        {Order: 160, New: NewAlertEpisodePrivacyRuleResource},
        {Order: 178, New: NewIncidentLabelRuleResource},
        {Order: 179, New: NewScheduledMaintenanceOwnerRuleResource},
        {Order: 214, New: NewDockerHostOwnerRuleResource},
        {Order: 224, New: NewOpenstackCloudLabelRuleResource},
        {Order: 244, New: NewMonitorStatusEventResource},
        {Order: 251, New: NewStatusPageAnnouncementResource},
        {Order: 267, New: NewWorkflowVariableResource},
        {Order: 279, New: NewRunnerTeamOwnerResource},
        {Order: 338, New: NewTelemetryIngestionKeyResource},
        {Order: 419, New: NewOpenstackCloudTeamOwnerResource},
        {Order: 434, New: NewXcpNgPoolResource},
        {Order: 467, New: NewDatabaseFeedResource},
        {Order: 476, New: NewQueueOwnerRuleResource},
        {Order: 487, New: NewOpenstackCloudLabelRuleLegacyResource},
        {Order: 502, New: NewOpenstackCloudTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 224, Name: "openstack_cloud_label_rule", LegacyName: "open_stack_cloud_label_rule", New: NewOpenstackCloudLabelRuleResource, NewLegacy: NewOpenstackCloudLabelRuleLegacyResource},
        {Order: 419, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerResource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyResource},
    })
}
