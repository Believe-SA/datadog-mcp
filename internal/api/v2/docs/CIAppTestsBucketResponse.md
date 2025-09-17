# CIAppTestsBucketResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**By** | Pointer to **map[string]interface{}** | The key-value pairs for each group-by. | [optional] 
**Computes** | Pointer to [**map[string]CIAppAggregateBucketValue**](CIAppAggregateBucketValue.md) | A map of the metric name to value for regular compute, or a list of values for a timeseries. | [optional] 

## Methods

### NewCIAppTestsBucketResponse

`func NewCIAppTestsBucketResponse() *CIAppTestsBucketResponse`

NewCIAppTestsBucketResponse instantiates a new CIAppTestsBucketResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppTestsBucketResponseWithDefaults

`func NewCIAppTestsBucketResponseWithDefaults() *CIAppTestsBucketResponse`

NewCIAppTestsBucketResponseWithDefaults instantiates a new CIAppTestsBucketResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBy

`func (o *CIAppTestsBucketResponse) GetBy() map[string]interface{}`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *CIAppTestsBucketResponse) GetByOk() (*map[string]interface{}, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *CIAppTestsBucketResponse) SetBy(v map[string]interface{})`

SetBy sets By field to given value.

### HasBy

`func (o *CIAppTestsBucketResponse) HasBy() bool`

HasBy returns a boolean if a field has been set.

### GetComputes

`func (o *CIAppTestsBucketResponse) GetComputes() map[string]CIAppAggregateBucketValue`

GetComputes returns the Computes field if non-nil, zero value otherwise.

### GetComputesOk

`func (o *CIAppTestsBucketResponse) GetComputesOk() (*map[string]CIAppAggregateBucketValue, bool)`

GetComputesOk returns a tuple with the Computes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComputes

`func (o *CIAppTestsBucketResponse) SetComputes(v map[string]CIAppAggregateBucketValue)`

SetComputes sets Computes field to given value.

### HasComputes

`func (o *CIAppTestsBucketResponse) HasComputes() bool`

HasComputes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


