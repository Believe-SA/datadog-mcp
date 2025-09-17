# RUMBucketResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**By** | Pointer to **map[string]string** | The key-value pairs for each group-by. | [optional] 
**Computes** | Pointer to [**map[string]RUMAggregateBucketValue**](RUMAggregateBucketValue.md) | A map of the metric name to value for regular compute, or a list of values for a timeseries. | [optional] 

## Methods

### NewRUMBucketResponse

`func NewRUMBucketResponse() *RUMBucketResponse`

NewRUMBucketResponse instantiates a new RUMBucketResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMBucketResponseWithDefaults

`func NewRUMBucketResponseWithDefaults() *RUMBucketResponse`

NewRUMBucketResponseWithDefaults instantiates a new RUMBucketResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBy

`func (o *RUMBucketResponse) GetBy() map[string]string`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *RUMBucketResponse) GetByOk() (*map[string]string, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *RUMBucketResponse) SetBy(v map[string]string)`

SetBy sets By field to given value.

### HasBy

`func (o *RUMBucketResponse) HasBy() bool`

HasBy returns a boolean if a field has been set.

### GetComputes

`func (o *RUMBucketResponse) GetComputes() map[string]RUMAggregateBucketValue`

GetComputes returns the Computes field if non-nil, zero value otherwise.

### GetComputesOk

`func (o *RUMBucketResponse) GetComputesOk() (*map[string]RUMAggregateBucketValue, bool)`

GetComputesOk returns a tuple with the Computes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComputes

`func (o *RUMBucketResponse) SetComputes(v map[string]RUMAggregateBucketValue)`

SetComputes sets Computes field to given value.

### HasComputes

`func (o *RUMBucketResponse) HasComputes() bool`

HasComputes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


