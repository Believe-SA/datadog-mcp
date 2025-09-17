# GCPSTSServiceAccountAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountTags** | Pointer to **[]string** | Tags to be associated with GCP metrics and service checks from your account. | [optional] 
**Automute** | Pointer to **bool** | Silence monitors for expected GCE instance shutdowns. | [optional] 
**ClientEmail** | Pointer to **string** | Your service account email address. | [optional] 
**CloudRunRevisionFilters** | Pointer to **[]string** | List of filters to limit the Cloud Run revisions that are pulled into Datadog by using tags. Only Cloud Run revision resources that apply to specified filters are imported into Datadog. | [optional] 
**HostFilters** | Pointer to **[]string** | Your Host Filters. | [optional] 
**IsCspmEnabled** | Pointer to **bool** | When enabled, Datadog will activate the Cloud Security Monitoring product for this service account. Note: This requires resource_collection_enabled to be set to true. | [optional] 
**IsPerProjectQuotaEnabled** | Pointer to **bool** | When enabled, Datadog applies the &#x60;X-Goog-User-Project&#x60; header, attributing Google Cloud billing and quota usage to the project being monitored rather than the default service account project. | [optional] [default to false]
**IsResourceChangeCollectionEnabled** | Pointer to **bool** | When enabled, Datadog scans for all resource change data in your Google Cloud environment. | [optional] [default to false]
**IsSecurityCommandCenterEnabled** | Pointer to **bool** | When enabled, Datadog will attempt to collect Security Command Center Findings. Note: This requires additional permissions on the service account. | [optional] [default to false]
**MetricNamespaceConfigs** | Pointer to [**[]GCPMetricNamespaceConfig**](GCPMetricNamespaceConfig.md) | Configurations for GCP metric namespaces. | [optional] 
**ResourceCollectionEnabled** | Pointer to **bool** | When enabled, Datadog scans for all resources in your GCP environment. | [optional] 

## Methods

### NewGCPSTSServiceAccountAttributes

`func NewGCPSTSServiceAccountAttributes() *GCPSTSServiceAccountAttributes`

NewGCPSTSServiceAccountAttributes instantiates a new GCPSTSServiceAccountAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPSTSServiceAccountAttributesWithDefaults

`func NewGCPSTSServiceAccountAttributesWithDefaults() *GCPSTSServiceAccountAttributes`

NewGCPSTSServiceAccountAttributesWithDefaults instantiates a new GCPSTSServiceAccountAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountTags

`func (o *GCPSTSServiceAccountAttributes) GetAccountTags() []string`

GetAccountTags returns the AccountTags field if non-nil, zero value otherwise.

### GetAccountTagsOk

`func (o *GCPSTSServiceAccountAttributes) GetAccountTagsOk() (*[]string, bool)`

GetAccountTagsOk returns a tuple with the AccountTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountTags

`func (o *GCPSTSServiceAccountAttributes) SetAccountTags(v []string)`

SetAccountTags sets AccountTags field to given value.

### HasAccountTags

`func (o *GCPSTSServiceAccountAttributes) HasAccountTags() bool`

HasAccountTags returns a boolean if a field has been set.

### GetAutomute

`func (o *GCPSTSServiceAccountAttributes) GetAutomute() bool`

GetAutomute returns the Automute field if non-nil, zero value otherwise.

### GetAutomuteOk

`func (o *GCPSTSServiceAccountAttributes) GetAutomuteOk() (*bool, bool)`

GetAutomuteOk returns a tuple with the Automute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutomute

`func (o *GCPSTSServiceAccountAttributes) SetAutomute(v bool)`

SetAutomute sets Automute field to given value.

### HasAutomute

`func (o *GCPSTSServiceAccountAttributes) HasAutomute() bool`

HasAutomute returns a boolean if a field has been set.

### GetClientEmail

`func (o *GCPSTSServiceAccountAttributes) GetClientEmail() string`

GetClientEmail returns the ClientEmail field if non-nil, zero value otherwise.

### GetClientEmailOk

`func (o *GCPSTSServiceAccountAttributes) GetClientEmailOk() (*string, bool)`

GetClientEmailOk returns a tuple with the ClientEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientEmail

`func (o *GCPSTSServiceAccountAttributes) SetClientEmail(v string)`

SetClientEmail sets ClientEmail field to given value.

### HasClientEmail

`func (o *GCPSTSServiceAccountAttributes) HasClientEmail() bool`

HasClientEmail returns a boolean if a field has been set.

### GetCloudRunRevisionFilters

`func (o *GCPSTSServiceAccountAttributes) GetCloudRunRevisionFilters() []string`

GetCloudRunRevisionFilters returns the CloudRunRevisionFilters field if non-nil, zero value otherwise.

### GetCloudRunRevisionFiltersOk

`func (o *GCPSTSServiceAccountAttributes) GetCloudRunRevisionFiltersOk() (*[]string, bool)`

GetCloudRunRevisionFiltersOk returns a tuple with the CloudRunRevisionFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudRunRevisionFilters

`func (o *GCPSTSServiceAccountAttributes) SetCloudRunRevisionFilters(v []string)`

SetCloudRunRevisionFilters sets CloudRunRevisionFilters field to given value.

### HasCloudRunRevisionFilters

`func (o *GCPSTSServiceAccountAttributes) HasCloudRunRevisionFilters() bool`

HasCloudRunRevisionFilters returns a boolean if a field has been set.

### GetHostFilters

`func (o *GCPSTSServiceAccountAttributes) GetHostFilters() []string`

GetHostFilters returns the HostFilters field if non-nil, zero value otherwise.

### GetHostFiltersOk

`func (o *GCPSTSServiceAccountAttributes) GetHostFiltersOk() (*[]string, bool)`

GetHostFiltersOk returns a tuple with the HostFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostFilters

`func (o *GCPSTSServiceAccountAttributes) SetHostFilters(v []string)`

SetHostFilters sets HostFilters field to given value.

### HasHostFilters

`func (o *GCPSTSServiceAccountAttributes) HasHostFilters() bool`

HasHostFilters returns a boolean if a field has been set.

### GetIsCspmEnabled

`func (o *GCPSTSServiceAccountAttributes) GetIsCspmEnabled() bool`

GetIsCspmEnabled returns the IsCspmEnabled field if non-nil, zero value otherwise.

### GetIsCspmEnabledOk

`func (o *GCPSTSServiceAccountAttributes) GetIsCspmEnabledOk() (*bool, bool)`

GetIsCspmEnabledOk returns a tuple with the IsCspmEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCspmEnabled

`func (o *GCPSTSServiceAccountAttributes) SetIsCspmEnabled(v bool)`

SetIsCspmEnabled sets IsCspmEnabled field to given value.

### HasIsCspmEnabled

`func (o *GCPSTSServiceAccountAttributes) HasIsCspmEnabled() bool`

HasIsCspmEnabled returns a boolean if a field has been set.

### GetIsPerProjectQuotaEnabled

`func (o *GCPSTSServiceAccountAttributes) GetIsPerProjectQuotaEnabled() bool`

GetIsPerProjectQuotaEnabled returns the IsPerProjectQuotaEnabled field if non-nil, zero value otherwise.

### GetIsPerProjectQuotaEnabledOk

`func (o *GCPSTSServiceAccountAttributes) GetIsPerProjectQuotaEnabledOk() (*bool, bool)`

GetIsPerProjectQuotaEnabledOk returns a tuple with the IsPerProjectQuotaEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPerProjectQuotaEnabled

`func (o *GCPSTSServiceAccountAttributes) SetIsPerProjectQuotaEnabled(v bool)`

SetIsPerProjectQuotaEnabled sets IsPerProjectQuotaEnabled field to given value.

### HasIsPerProjectQuotaEnabled

`func (o *GCPSTSServiceAccountAttributes) HasIsPerProjectQuotaEnabled() bool`

HasIsPerProjectQuotaEnabled returns a boolean if a field has been set.

### GetIsResourceChangeCollectionEnabled

`func (o *GCPSTSServiceAccountAttributes) GetIsResourceChangeCollectionEnabled() bool`

GetIsResourceChangeCollectionEnabled returns the IsResourceChangeCollectionEnabled field if non-nil, zero value otherwise.

### GetIsResourceChangeCollectionEnabledOk

`func (o *GCPSTSServiceAccountAttributes) GetIsResourceChangeCollectionEnabledOk() (*bool, bool)`

GetIsResourceChangeCollectionEnabledOk returns a tuple with the IsResourceChangeCollectionEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsResourceChangeCollectionEnabled

`func (o *GCPSTSServiceAccountAttributes) SetIsResourceChangeCollectionEnabled(v bool)`

SetIsResourceChangeCollectionEnabled sets IsResourceChangeCollectionEnabled field to given value.

### HasIsResourceChangeCollectionEnabled

`func (o *GCPSTSServiceAccountAttributes) HasIsResourceChangeCollectionEnabled() bool`

HasIsResourceChangeCollectionEnabled returns a boolean if a field has been set.

### GetIsSecurityCommandCenterEnabled

`func (o *GCPSTSServiceAccountAttributes) GetIsSecurityCommandCenterEnabled() bool`

GetIsSecurityCommandCenterEnabled returns the IsSecurityCommandCenterEnabled field if non-nil, zero value otherwise.

### GetIsSecurityCommandCenterEnabledOk

`func (o *GCPSTSServiceAccountAttributes) GetIsSecurityCommandCenterEnabledOk() (*bool, bool)`

GetIsSecurityCommandCenterEnabledOk returns a tuple with the IsSecurityCommandCenterEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSecurityCommandCenterEnabled

`func (o *GCPSTSServiceAccountAttributes) SetIsSecurityCommandCenterEnabled(v bool)`

SetIsSecurityCommandCenterEnabled sets IsSecurityCommandCenterEnabled field to given value.

### HasIsSecurityCommandCenterEnabled

`func (o *GCPSTSServiceAccountAttributes) HasIsSecurityCommandCenterEnabled() bool`

HasIsSecurityCommandCenterEnabled returns a boolean if a field has been set.

### GetMetricNamespaceConfigs

`func (o *GCPSTSServiceAccountAttributes) GetMetricNamespaceConfigs() []GCPMetricNamespaceConfig`

GetMetricNamespaceConfigs returns the MetricNamespaceConfigs field if non-nil, zero value otherwise.

### GetMetricNamespaceConfigsOk

`func (o *GCPSTSServiceAccountAttributes) GetMetricNamespaceConfigsOk() (*[]GCPMetricNamespaceConfig, bool)`

GetMetricNamespaceConfigsOk returns a tuple with the MetricNamespaceConfigs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricNamespaceConfigs

`func (o *GCPSTSServiceAccountAttributes) SetMetricNamespaceConfigs(v []GCPMetricNamespaceConfig)`

SetMetricNamespaceConfigs sets MetricNamespaceConfigs field to given value.

### HasMetricNamespaceConfigs

`func (o *GCPSTSServiceAccountAttributes) HasMetricNamespaceConfigs() bool`

HasMetricNamespaceConfigs returns a boolean if a field has been set.

### GetResourceCollectionEnabled

`func (o *GCPSTSServiceAccountAttributes) GetResourceCollectionEnabled() bool`

GetResourceCollectionEnabled returns the ResourceCollectionEnabled field if non-nil, zero value otherwise.

### GetResourceCollectionEnabledOk

`func (o *GCPSTSServiceAccountAttributes) GetResourceCollectionEnabledOk() (*bool, bool)`

GetResourceCollectionEnabledOk returns a tuple with the ResourceCollectionEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceCollectionEnabled

`func (o *GCPSTSServiceAccountAttributes) SetResourceCollectionEnabled(v bool)`

SetResourceCollectionEnabled sets ResourceCollectionEnabled field to given value.

### HasResourceCollectionEnabled

`func (o *GCPSTSServiceAccountAttributes) HasResourceCollectionEnabled() bool`

HasResourceCollectionEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


