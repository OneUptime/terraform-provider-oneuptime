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
        {Order: 236, New: NewMonitorOwnerRuleDataSource},
        {Order: 251, New: NewProxmoxClusterOwnerRuleDataSource},
        {Order: 278, New: NewStatusPageDomainDataSource},
        {Order: 287, New: NewStatusPageHeaderLinkDataSource},
        {Order: 296, New: NewWorkflowDataSource},
        {Order: 396, New: NewInventoryItemRelationshipDataSource},
        {Order: 399, New: NewDashboardDomainDataSource},
        {Order: 480, New: NewIotDeviceCredentialDataSource},
        {Order: 513, New: NewCloudTagSettingDataSource},
        {Order: 535, New: NewQueueLabelRuleDataSource},
        {Order: 552, New: NewProfileDataSource},
        {Order: 581, New: NewIotDeviceCredentialLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 480, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialDataSource, NewLegacy: NewIotDeviceCredentialLegacyDataSource},
    })
}
