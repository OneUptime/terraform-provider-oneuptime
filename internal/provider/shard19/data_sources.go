package shard19

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard19", []OrderedDataSource{
        {Order: 46, New: NewAuditLogExportDataSource},
        {Order: 83, New: NewCloudTagSettingDataSource},
        {Order: 88, New: NewDashboardDomainDataSource},
        {Order: 246, New: NewInventoryItemRelationshipDataSource},
        {Order: 247, New: NewIotDeviceCredentialDataSource},
        {Order: 266, New: NewLogDropFilterDataSource},
        {Order: 274, New: NewQueueLabelRuleDataSource},
        {Order: 292, New: NewMonitorOwnerRuleDataSource},
        {Order: 327, New: NewOnCallPolicyDataSource},
        {Order: 365, New: NewProfileDataSource},
        {Order: 373, New: NewProxmoxClusterOwnerRuleDataSource},
        {Order: 424, New: NewSecurityCaseEvidenceDataSource},
        {Order: 448, New: NewWatchlistValueDataSource},
        {Order: 479, New: NewStatusPageDomainDataSource},
        {Order: 482, New: NewStatusPageHeaderLinkDataSource},
        {Order: 547, New: NewWorkflowDataSource},
        {Order: 568, New: NewIotDeviceCredentialLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 247, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialDataSource, NewLegacy: NewIotDeviceCredentialLegacyDataSource},
    })
}
