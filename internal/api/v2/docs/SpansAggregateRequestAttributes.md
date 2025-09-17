# SpansAggregateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | Pointer to [**[]SpansCompute**](SpansCompute.md) | The list of metrics or timeseries to compute for the retrieved buckets. | [optional] 
**Filter** | Pointer to [**SpansQueryFilter**](SpansQueryFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]SpansGroupBy**](SpansGroupBy.md) | The rules for the group by. | [optional] 
**Options** | Pointer to [**SpansQueryOptions**](SpansQueryOptions.md) |  | [optional] 

## Methods

### NewSpansAggregateRequestAttributes

`func NewSpansAggregateRequestAttributes() *SpansAggregateRequestAttributes`

NewSpansAggregateRequestAttributes instantiates a new SpansAggregateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansAggregateRequestAttributesWithDefaults

`func NewSpansAggregateRequestAttributesWithDefaults() *SpansAggregateRequestAttributes`

NewSpansAggregateRequestAttributesWithDefaults instantiates a new SpansAggregateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *SpansAggregateRequestAttributes) GetCompute() []SpansCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *SpansAggregateRequestAttributes) GetComputeOk() (*[]SpansCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *SpansAggregateRequestAttributes) SetCompute(v []SpansCompute)`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *SpansAggregateRequestAttributes) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetFilter

`func (o *SpansAggregateRequestAttributes) GetFilter() SpansQueryFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *SpansAggregateRequestAttributes) GetFilterOk() (*SpansQueryFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *SpansAggregateRequestAttributes) SetFilter(v SpansQueryFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *SpansAggregateRequestAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *SpansAggregateRequestAttributes) GetGroupBy() []SpansGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *SpansAggregateRequestAttributes) GetGroupByOk() (*[]SpansGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *SpansAggregateRequestAttributes) SetGroupBy(v []SpansGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *SpansAggregateRequestAttributes) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetOptions

`func (o *SpansAggregateRequestAttributes) GetOptions() SpansQueryOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SpansAggregateRequestAttributes) GetOptionsOk() (*SpansQueryOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SpansAggregateRequestAttributes) SetOptions(v SpansQueryOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *SpansAggregateRequestAttributes) HasOptions() bool`

HasOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


