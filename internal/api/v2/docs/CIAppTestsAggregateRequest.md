# CIAppTestsAggregateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | Pointer to [**[]CIAppCompute**](CIAppCompute.md) | The list of metrics or timeseries to compute for the retrieved buckets. | [optional] 
**Filter** | Pointer to [**CIAppTestsQueryFilter**](CIAppTestsQueryFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]CIAppTestsGroupBy**](CIAppTestsGroupBy.md) | The rules for the group-by. | [optional] 
**Options** | Pointer to [**CIAppQueryOptions**](CIAppQueryOptions.md) |  | [optional] 

## Methods

### NewCIAppTestsAggregateRequest

`func NewCIAppTestsAggregateRequest() *CIAppTestsAggregateRequest`

NewCIAppTestsAggregateRequest instantiates a new CIAppTestsAggregateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppTestsAggregateRequestWithDefaults

`func NewCIAppTestsAggregateRequestWithDefaults() *CIAppTestsAggregateRequest`

NewCIAppTestsAggregateRequestWithDefaults instantiates a new CIAppTestsAggregateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *CIAppTestsAggregateRequest) GetCompute() []CIAppCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *CIAppTestsAggregateRequest) GetComputeOk() (*[]CIAppCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *CIAppTestsAggregateRequest) SetCompute(v []CIAppCompute)`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *CIAppTestsAggregateRequest) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetFilter

`func (o *CIAppTestsAggregateRequest) GetFilter() CIAppTestsQueryFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *CIAppTestsAggregateRequest) GetFilterOk() (*CIAppTestsQueryFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *CIAppTestsAggregateRequest) SetFilter(v CIAppTestsQueryFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *CIAppTestsAggregateRequest) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *CIAppTestsAggregateRequest) GetGroupBy() []CIAppTestsGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *CIAppTestsAggregateRequest) GetGroupByOk() (*[]CIAppTestsGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *CIAppTestsAggregateRequest) SetGroupBy(v []CIAppTestsGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *CIAppTestsAggregateRequest) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetOptions

`func (o *CIAppTestsAggregateRequest) GetOptions() CIAppQueryOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CIAppTestsAggregateRequest) GetOptionsOk() (*CIAppQueryOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CIAppTestsAggregateRequest) SetOptions(v CIAppQueryOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *CIAppTestsAggregateRequest) HasOptions() bool`

HasOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


