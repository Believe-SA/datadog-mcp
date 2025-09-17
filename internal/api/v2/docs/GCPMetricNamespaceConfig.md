# GCPMetricNamespaceConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Disabled** | Pointer to **bool** | When disabled, Datadog does not collect metrics that are related to this GCP metric namespace. | [optional] [default to false]
**Id** | Pointer to **string** | The id of the GCP metric namespace. | [optional] 

## Methods

### NewGCPMetricNamespaceConfig

`func NewGCPMetricNamespaceConfig() *GCPMetricNamespaceConfig`

NewGCPMetricNamespaceConfig instantiates a new GCPMetricNamespaceConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPMetricNamespaceConfigWithDefaults

`func NewGCPMetricNamespaceConfigWithDefaults() *GCPMetricNamespaceConfig`

NewGCPMetricNamespaceConfigWithDefaults instantiates a new GCPMetricNamespaceConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisabled

`func (o *GCPMetricNamespaceConfig) GetDisabled() bool`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *GCPMetricNamespaceConfig) GetDisabledOk() (*bool, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *GCPMetricNamespaceConfig) SetDisabled(v bool)`

SetDisabled sets Disabled field to given value.

### HasDisabled

`func (o *GCPMetricNamespaceConfig) HasDisabled() bool`

HasDisabled returns a boolean if a field has been set.

### GetId

`func (o *GCPMetricNamespaceConfig) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GCPMetricNamespaceConfig) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GCPMetricNamespaceConfig) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GCPMetricNamespaceConfig) HasId() bool`

HasId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


