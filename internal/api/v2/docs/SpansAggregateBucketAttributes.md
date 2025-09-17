# SpansAggregateBucketAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**By** | Pointer to **map[string]interface{}** | The key, value pairs for each group by. | [optional] 
**Compute** | Pointer to **map[string]interface{}** | The compute data. | [optional] 
**Computes** | Pointer to [**map[string]SpansAggregateBucketValue**](SpansAggregateBucketValue.md) | A map of the metric name -&gt; value for regular compute or list of values for a timeseries. | [optional] 

## Methods

### NewSpansAggregateBucketAttributes

`func NewSpansAggregateBucketAttributes() *SpansAggregateBucketAttributes`

NewSpansAggregateBucketAttributes instantiates a new SpansAggregateBucketAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansAggregateBucketAttributesWithDefaults

`func NewSpansAggregateBucketAttributesWithDefaults() *SpansAggregateBucketAttributes`

NewSpansAggregateBucketAttributesWithDefaults instantiates a new SpansAggregateBucketAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBy

`func (o *SpansAggregateBucketAttributes) GetBy() map[string]interface{}`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *SpansAggregateBucketAttributes) GetByOk() (*map[string]interface{}, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *SpansAggregateBucketAttributes) SetBy(v map[string]interface{})`

SetBy sets By field to given value.

### HasBy

`func (o *SpansAggregateBucketAttributes) HasBy() bool`

HasBy returns a boolean if a field has been set.

### GetCompute

`func (o *SpansAggregateBucketAttributes) GetCompute() map[string]interface{}`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *SpansAggregateBucketAttributes) GetComputeOk() (*map[string]interface{}, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *SpansAggregateBucketAttributes) SetCompute(v map[string]interface{})`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *SpansAggregateBucketAttributes) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetComputes

`func (o *SpansAggregateBucketAttributes) GetComputes() map[string]SpansAggregateBucketValue`

GetComputes returns the Computes field if non-nil, zero value otherwise.

### GetComputesOk

`func (o *SpansAggregateBucketAttributes) GetComputesOk() (*map[string]SpansAggregateBucketValue, bool)`

GetComputesOk returns a tuple with the Computes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComputes

`func (o *SpansAggregateBucketAttributes) SetComputes(v map[string]SpansAggregateBucketValue)`

SetComputes sets Computes field to given value.

### HasComputes

`func (o *SpansAggregateBucketAttributes) HasComputes() bool`

HasComputes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


