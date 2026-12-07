package shard19

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard19", []OrderedDataSource{
        {Order: 20, New: NewLogDropFilterDataSource},
        {Order: 24, New: NewWatchlistValueDataSource},
        {Order: 37, New: NewSecurityCaseEvidenceDataSource},
        {Order: 99, New: NewAuditLogExportDataSource},
        {Order: 118, New: NewOnCallPolicyDataSource},
        {Order: 238, New: NewMonitorOwnerRuleDataSource},
        {Order: 253, New: NewProxmoxClusterOwnerRuleDataSource},
        {Order: 281, New: NewStatusPageDomainDataSource},
        {Order: 290, New: NewStatusPageHeaderLinkDataSource},
        {Order: 299, New: NewWorkflowDataSource},
        {Order: 401, New: NewInventoryItemRelationshipDataSource},
        {Order: 405, New: NewDashboardDomainDataSource},
        {Order: 486, New: NewIotDeviceCredentialDataSource},
        {Order: 519, New: NewCloudTagSettingDataSource},
        {Order: 541, New: NewQueueLabelRuleDataSource},
        {Order: 558, New: NewProfileDataSource},
        {Order: 588, New: NewIotDeviceCredentialLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 486, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialDataSource, NewLegacy: NewIotDeviceCredentialLegacyDataSource},
    })
}
