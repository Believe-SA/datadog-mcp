# MetricMonitorAsset

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MetricAssetAttributes**](MetricAssetAttributes.md) |  | [optional] 
**Id** | **string** | The related monitor&#39;s ID. | 
**Type** | [**MetricMonitorType**](MetricMonitorType.md) |  | 

## Methods

### NewMetricMonitorAsset

`func NewMetricMonitorAsset(id string, type_ MetricMonitorType, ) *MetricMonitorAsset`

NewMetricMonitorAsset instantiates a new MetricMonitorAsset object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricMonitorAssetWithDefaults

`func NewMetricMonitorAssetWithDefaults() *MetricMonitorAsset`

NewMetricMonitorAssetWithDefaults instantiates a new MetricMonitorAsset object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MetricMonitorAsset) GetAttributes() MetricAssetAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MetricMonitorAsset) GetAttributesOk() (*MetricAssetAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MetricMonitorAsset) SetAttributes(v MetricAssetAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MetricMonitorAsset) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MetricMonitorAsset) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricMonitorAsset) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricMonitorAsset) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *MetricMonitorAsset) GetType() MetricMonitorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricMonitorAsset) GetTypeOk() (*MetricMonitorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricMonitorAsset) SetType(v MetricMonitorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


