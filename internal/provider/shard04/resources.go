package shard04

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard04", []OrderedResource{
        {Order: 26, New: NewAlertNoteTemplateResource},
        {Order: 40, New: NewApiKeyPermissionResource},
        {Order: 52, New: NewCloudConnectionResource},
        {Order: 76, New: NewDashboardUserOwnerResource},
        {Order: 131, New: NewExternalMcpServerResource},
        {Order: 161, New: NewIncidentEpisodePrivacyRuleResource},
        {Order: 189, New: NewIncidentSlaRuleResource},
        {Order: 202, New: NewIncomingCallPolicyUserOwnerResource},
        {Order: 210, New: NewIotFleetOwnerRuleResource},
        {Order: 243, New: NewMonitorGroupTeamOwnerResource},
        {Order: 285, New: NewEscalationRuleUserResource},
        {Order: 319, New: NewProxmoxClusterResource},
        {Order: 321, New: NewProxmoxClusterLabelRuleResource},
        {Order: 380, New: NewSecurityPlaybookRunResource},
        {Order: 396, New: NewSloBurnRateRuleResource},
        {Order: 423, New: NewStatusPageUserOwnerResource},
        {Order: 450, New: NewTeamOrLabelBudgetResource},
        {Order: 490, New: NewIotFleetOwnerRuleLegacyResource},
        {Order: 495, New: NewEscalationRuleUserLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 210, Name: "iot_fleet_owner_rule", LegacyName: "io_t_fleet_owner_rule", New: NewIotFleetOwnerRuleResource, NewLegacy: NewIotFleetOwnerRuleLegacyResource},
        {Order: 285, Name: "escalation_rule_user", LegacyName: "users_on_call_duty_escalation_rule", New: NewEscalationRuleUserResource, NewLegacy: NewEscalationRuleUserLegacyResource},
    })
}
