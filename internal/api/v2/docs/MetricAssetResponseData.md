# MetricAssetResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The metric name for this resource. | 
**Relationships** | Pointer to [**MetricAssetResponseRelationships**](MetricAssetResponseRelationships.md) |  | [optional] 
**Type** | [**MetricType**](MetricType.md) |  | [default to METRICS]

## Methods

### NewMetricAssetResponseData

`func NewMetricAssetResponseData(id string, type_ MetricType, ) *MetricAssetResponseData`

NewMetricAssetResponseData instantiates a new MetricAssetResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricAssetResponseDataWithDefaults

`func NewMetricAssetResponseDataWithDefaults() *MetricAssetResponseData`

NewMetricAssetResponseDataWithDefaults instantiates a new MetricAssetResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *MetricAssetResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricAssetResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricAssetResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *MetricAssetResponseData) GetRelationships() MetricAssetResponseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *MetricAssetResponseData) GetRelationshipsOk() (*MetricAssetResponseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *MetricAssetResponseData) SetRelationships(v MetricAssetResponseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *MetricAssetResponseData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *MetricAssetResponseData) GetType() MetricType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricAssetResponseData) GetTypeOk() (*MetricType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricAssetResponseData) SetType(v MetricType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


