# CIAppPipelinesBucketResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**By** | Pointer to **map[string]interface{}** | The key-value pairs for each group-by. | [optional] 
**Computes** | Pointer to [**map[string]CIAppAggregateBucketValue**](CIAppAggregateBucketValue.md) | A map of the metric name to value for regular compute, or a list of values for a timeseries. | [optional] 

## Methods

### NewCIAppPipelinesBucketResponse

`func NewCIAppPipelinesBucketResponse() *CIAppPipelinesBucketResponse`

NewCIAppPipelinesBucketResponse instantiates a new CIAppPipelinesBucketResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelinesBucketResponseWithDefaults

`func NewCIAppPipelinesBucketResponseWithDefaults() *CIAppPipelinesBucketResponse`

NewCIAppPipelinesBucketResponseWithDefaults instantiates a new CIAppPipelinesBucketResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBy

`func (o *CIAppPipelinesBucketResponse) GetBy() map[string]interface{}`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *CIAppPipelinesBucketResponse) GetByOk() (*map[string]interface{}, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *CIAppPipelinesBucketResponse) SetBy(v map[string]interface{})`

SetBy sets By field to given value.

### HasBy

`func (o *CIAppPipelinesBucketResponse) HasBy() bool`

HasBy returns a boolean if a field has been set.

### GetComputes

`func (o *CIAppPipelinesBucketResponse) GetComputes() map[string]CIAppAggregateBucketValue`

GetComputes returns the Computes field if non-nil, zero value otherwise.

### GetComputesOk

`func (o *CIAppPipelinesBucketResponse) GetComputesOk() (*map[string]CIAppAggregateBucketValue, bool)`

GetComputesOk returns a tuple with the Computes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComputes

`func (o *CIAppPipelinesBucketResponse) SetComputes(v map[string]CIAppAggregateBucketValue)`

SetComputes sets Computes field to given value.

### HasComputes

`func (o *CIAppPipelinesBucketResponse) HasComputes() bool`

HasComputes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


