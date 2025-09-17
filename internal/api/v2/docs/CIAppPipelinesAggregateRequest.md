# CIAppPipelinesAggregateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | Pointer to [**[]CIAppCompute**](CIAppCompute.md) | The list of metrics or timeseries to compute for the retrieved buckets. | [optional] 
**Filter** | Pointer to [**CIAppPipelinesQueryFilter**](CIAppPipelinesQueryFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]CIAppPipelinesGroupBy**](CIAppPipelinesGroupBy.md) | The rules for the group-by. | [optional] 
**Options** | Pointer to [**CIAppQueryOptions**](CIAppQueryOptions.md) |  | [optional] 

## Methods

### NewCIAppPipelinesAggregateRequest

`func NewCIAppPipelinesAggregateRequest() *CIAppPipelinesAggregateRequest`

NewCIAppPipelinesAggregateRequest instantiates a new CIAppPipelinesAggregateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelinesAggregateRequestWithDefaults

`func NewCIAppPipelinesAggregateRequestWithDefaults() *CIAppPipelinesAggregateRequest`

NewCIAppPipelinesAggregateRequestWithDefaults instantiates a new CIAppPipelinesAggregateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *CIAppPipelinesAggregateRequest) GetCompute() []CIAppCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *CIAppPipelinesAggregateRequest) GetComputeOk() (*[]CIAppCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *CIAppPipelinesAggregateRequest) SetCompute(v []CIAppCompute)`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *CIAppPipelinesAggregateRequest) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetFilter

`func (o *CIAppPipelinesAggregateRequest) GetFilter() CIAppPipelinesQueryFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *CIAppPipelinesAggregateRequest) GetFilterOk() (*CIAppPipelinesQueryFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *CIAppPipelinesAggregateRequest) SetFilter(v CIAppPipelinesQueryFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *CIAppPipelinesAggregateRequest) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *CIAppPipelinesAggregateRequest) GetGroupBy() []CIAppPipelinesGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *CIAppPipelinesAggregateRequest) GetGroupByOk() (*[]CIAppPipelinesGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *CIAppPipelinesAggregateRequest) SetGroupBy(v []CIAppPipelinesGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *CIAppPipelinesAggregateRequest) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetOptions

`func (o *CIAppPipelinesAggregateRequest) GetOptions() CIAppQueryOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CIAppPipelinesAggregateRequest) GetOptionsOk() (*CIAppQueryOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CIAppPipelinesAggregateRequest) SetOptions(v CIAppQueryOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *CIAppPipelinesAggregateRequest) HasOptions() bool`

HasOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


