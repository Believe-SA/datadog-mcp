# SpansMetricUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | Pointer to [**SpansMetricUpdateCompute**](SpansMetricUpdateCompute.md) |  | [optional] 
**Filter** | Pointer to [**SpansMetricFilter**](SpansMetricFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]SpansMetricGroupBy**](SpansMetricGroupBy.md) | The rules for the group by. | [optional] 

## Methods

### NewSpansMetricUpdateAttributes

`func NewSpansMetricUpdateAttributes() *SpansMetricUpdateAttributes`

NewSpansMetricUpdateAttributes instantiates a new SpansMetricUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricUpdateAttributesWithDefaults

`func NewSpansMetricUpdateAttributesWithDefaults() *SpansMetricUpdateAttributes`

NewSpansMetricUpdateAttributesWithDefaults instantiates a new SpansMetricUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *SpansMetricUpdateAttributes) GetCompute() SpansMetricUpdateCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *SpansMetricUpdateAttributes) GetComputeOk() (*SpansMetricUpdateCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *SpansMetricUpdateAttributes) SetCompute(v SpansMetricUpdateCompute)`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *SpansMetricUpdateAttributes) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetFilter

`func (o *SpansMetricUpdateAttributes) GetFilter() SpansMetricFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *SpansMetricUpdateAttributes) GetFilterOk() (*SpansMetricFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *SpansMetricUpdateAttributes) SetFilter(v SpansMetricFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *SpansMetricUpdateAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *SpansMetricUpdateAttributes) GetGroupBy() []SpansMetricGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *SpansMetricUpdateAttributes) GetGroupByOk() (*[]SpansMetricGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *SpansMetricUpdateAttributes) SetGroupBy(v []SpansMetricGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *SpansMetricUpdateAttributes) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


