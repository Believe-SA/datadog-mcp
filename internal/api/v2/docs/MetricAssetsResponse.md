# MetricAssetsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**MetricAssetResponseData**](MetricAssetResponseData.md) |  | [optional] 
**Included** | Pointer to [**[]MetricAssetResponseIncluded**](MetricAssetResponseIncluded.md) | Array of objects related to the metric assets. | [optional] 

## Methods

### NewMetricAssetsResponse

`func NewMetricAssetsResponse() *MetricAssetsResponse`

NewMetricAssetsResponse instantiates a new MetricAssetsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricAssetsResponseWithDefaults

`func NewMetricAssetsResponseWithDefaults() *MetricAssetsResponse`

NewMetricAssetsResponseWithDefaults instantiates a new MetricAssetsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MetricAssetsResponse) GetData() MetricAssetResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MetricAssetsResponse) GetDataOk() (*MetricAssetResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MetricAssetsResponse) SetData(v MetricAssetResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *MetricAssetsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *MetricAssetsResponse) GetIncluded() []MetricAssetResponseIncluded`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *MetricAssetsResponse) GetIncludedOk() (*[]MetricAssetResponseIncluded, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *MetricAssetsResponse) SetIncluded(v []MetricAssetResponseIncluded)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *MetricAssetsResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


