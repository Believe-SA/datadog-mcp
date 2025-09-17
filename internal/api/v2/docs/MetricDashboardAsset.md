# MetricDashboardAsset

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MetricDashboardAttributes**](MetricDashboardAttributes.md) |  | [optional] 
**Id** | **string** | The related dashboard&#39;s ID. | 
**Type** | [**MetricDashboardType**](MetricDashboardType.md) |  | 

## Methods

### NewMetricDashboardAsset

`func NewMetricDashboardAsset(id string, type_ MetricDashboardType, ) *MetricDashboardAsset`

NewMetricDashboardAsset instantiates a new MetricDashboardAsset object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricDashboardAssetWithDefaults

`func NewMetricDashboardAssetWithDefaults() *MetricDashboardAsset`

NewMetricDashboardAssetWithDefaults instantiates a new MetricDashboardAsset object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MetricDashboardAsset) GetAttributes() MetricDashboardAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MetricDashboardAsset) GetAttributesOk() (*MetricDashboardAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MetricDashboardAsset) SetAttributes(v MetricDashboardAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MetricDashboardAsset) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MetricDashboardAsset) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricDashboardAsset) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricDashboardAsset) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *MetricDashboardAsset) GetType() MetricDashboardType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricDashboardAsset) GetTypeOk() (*MetricDashboardType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricDashboardAsset) SetType(v MetricDashboardType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


