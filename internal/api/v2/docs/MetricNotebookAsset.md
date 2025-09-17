# MetricNotebookAsset

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MetricAssetAttributes**](MetricAssetAttributes.md) |  | [optional] 
**Id** | **string** | The related notebook&#39;s ID. | 
**Type** | [**MetricNotebookType**](MetricNotebookType.md) |  | 

## Methods

### NewMetricNotebookAsset

`func NewMetricNotebookAsset(id string, type_ MetricNotebookType, ) *MetricNotebookAsset`

NewMetricNotebookAsset instantiates a new MetricNotebookAsset object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricNotebookAssetWithDefaults

`func NewMetricNotebookAssetWithDefaults() *MetricNotebookAsset`

NewMetricNotebookAssetWithDefaults instantiates a new MetricNotebookAsset object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MetricNotebookAsset) GetAttributes() MetricAssetAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MetricNotebookAsset) GetAttributesOk() (*MetricAssetAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MetricNotebookAsset) SetAttributes(v MetricAssetAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MetricNotebookAsset) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MetricNotebookAsset) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricNotebookAsset) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricNotebookAsset) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *MetricNotebookAsset) GetType() MetricNotebookType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricNotebookAsset) GetTypeOk() (*MetricNotebookType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricNotebookAsset) SetType(v MetricNotebookType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


