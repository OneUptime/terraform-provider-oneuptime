package shard22

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard22", []OrderedDataSource{
        {Order: 22, New: NewAlertEpisodePrivacyRuleDataSource},
        {Order: 32, New: NewAlertOnCallRuleDataSource},
        {Order: 41, New: NewAlertStateTimelineDataSource},
        {Order: 47, New: NewAuditLogDataSource},
        {Order: 73, New: NewRequiredTagDataSource},
        {Order: 133, New: NewDataStoreAccessEntryDataSource},
        {Order: 158, New: NewDockerSwarmClusterLabelRuleDataSource},
        {Order: 205, New: NewIncidentLabelRuleDataSource},
        {Order: 262, New: NewLlmLogDataSource},
        {Order: 286, New: NewMonitorGroupDataSource},
        {Order: 293, New: NewMonitorTeamOwnerDataSource},
        {Order: 314, New: NewNetworkDeviceRoleDataSource},
        {Order: 322, New: NewNetworkSiteUserOwnerDataSource},
        {Order: 347, New: NewOnCallScheduleLayerUserDataSource},
        {Order: 351, New: NewOpenstackCloudLabelRuleDataSource},
        {Order: 362, New: NewProbeDataSource},
        {Order: 374, New: NewProxmoxClusterTeamOwnerDataSource},
        {Order: 390, New: NewRunbookUserOwnerDataSource},
        {Order: 430, New: NewSecurityCaseStatusDataSource},
        {Order: 433, New: NewSecurityDetectionDataSource},
        {Order: 451, New: NewServerlessFunctionOwnerRuleDataSource},
        {Order: 498, New: NewStatusPageSubscriberNotificationTemplateDataSource},
        {Order: 502, New: NewStorageArrayOwnerRuleDataSource},
        {Order: 507, New: NewTeamComplianceSettingDataSource},
        {Order: 559, New: NewXcpNgPoolDataSource},
        {Order: 578, New: NewOpenstackCloudLabelRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 351, Name: "openstack_cloud_label_rule", LegacyName: "open_stack_cloud_label_rule", New: NewOpenstackCloudLabelRuleDataSource, NewLegacy: NewOpenstackCloudLabelRuleLegacyDataSource},
    })
}
