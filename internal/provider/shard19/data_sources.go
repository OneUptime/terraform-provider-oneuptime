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
        {Order: 254, New: NewProxmoxClusterOwnerRuleDataSource},
        {Order: 282, New: NewStatusPageDomainDataSource},
        {Order: 291, New: NewStatusPageHeaderLinkDataSource},
        {Order: 300, New: NewWorkflowDataSource},
        {Order: 402, New: NewInventoryItemRelationshipDataSource},
        {Order: 406, New: NewDashboardDomainDataSource},
        {Order: 487, New: NewIotDeviceCredentialDataSource},
        {Order: 521, New: NewCloudTagSettingDataSource},
        {Order: 543, New: NewQueueLabelRuleDataSource},
        {Order: 560, New: NewProfileDataSource},
        {Order: 590, New: NewIotDeviceCredentialLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 487, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialDataSource, NewLegacy: NewIotDeviceCredentialLegacyDataSource},
    })
}
