package shard04

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard04", []OrderedResource{
        {Order: 37, New: NewSecurityPlaybookRunResource},
        {Order: 87, New: NewApiKeyPermissionResource},
        {Order: 95, New: NewEscalationRuleUserResource},
        {Order: 142, New: NewAlertNoteTemplateResource},
        {Order: 184, New: NewIncidentEpisodePrivacyRuleResource},
        {Order: 186, New: NewIncidentSlaRuleResource},
        {Order: 192, New: NewSloBurnRateRuleResource},
        {Order: 223, New: NewProxmoxClusterLabelRuleResource},
        {Order: 226, New: NewIotFleetOwnerRuleResource},
        {Order: 277, New: NewExternalMcpServerResource},
        {Order: 293, New: NewStatusPageUserOwnerResource},
        {Order: 300, New: NewMonitorGroupTeamOwnerResource},
        {Order: 319, New: NewIncomingCallPolicyUserOwnerResource},
        {Order: 339, New: NewTeamOrLabelBudgetResource},
        {Order: 354, New: NewDashboardUserOwnerResource},
        {Order: 415, New: NewProxmoxClusterResource},
        {Order: 460, New: NewCloudConnectionResource},
        {Order: 486, New: NewEscalationRuleUserLegacyResource},
        {Order: 489, New: NewIotFleetOwnerRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 95, Name: "escalation_rule_user", LegacyName: "users_on_call_duty_escalation_rule", New: NewEscalationRuleUserResource, NewLegacy: NewEscalationRuleUserLegacyResource},
        {Order: 226, Name: "iot_fleet_owner_rule", LegacyName: "io_t_fleet_owner_rule", New: NewIotFleetOwnerRuleResource, NewLegacy: NewIotFleetOwnerRuleLegacyResource},
    })
}
