# MetricSLOAsset

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MetricAssetAttributes**](MetricAssetAttributes.md) |  | [optional] 
**Id** | **string** | The SLO ID. | 
**Type** | [**MetricSLOType**](MetricSLOType.md) |  | 

## Methods

### NewMetricSLOAsset

`func NewMetricSLOAsset(id string, type_ MetricSLOType, ) *MetricSLOAsset`

NewMetricSLOAsset instantiates a new MetricSLOAsset object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricSLOAssetWithDefaults

`func NewMetricSLOAssetWithDefaults() *MetricSLOAsset`

NewMetricSLOAssetWithDefaults instantiates a new MetricSLOAsset object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MetricSLOAsset) GetAttributes() MetricAssetAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MetricSLOAsset) GetAttributesOk() (*MetricAssetAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MetricSLOAsset) SetAttributes(v MetricAssetAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MetricSLOAsset) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MetricSLOAsset) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricSLOAsset) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricSLOAsset) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *MetricSLOAsset) GetType() MetricSLOType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricSLOAsset) GetTypeOk() (*MetricSLOType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricSLOAsset) SetType(v MetricSLOType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


