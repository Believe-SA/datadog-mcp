# SpansMetricCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | [**SpansMetricCompute**](SpansMetricCompute.md) |  | 
**Filter** | Pointer to [**SpansMetricFilter**](SpansMetricFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]SpansMetricGroupBy**](SpansMetricGroupBy.md) | The rules for the group by. | [optional] 

## Methods

### NewSpansMetricCreateAttributes

`func NewSpansMetricCreateAttributes(compute SpansMetricCompute, ) *SpansMetricCreateAttributes`

NewSpansMetricCreateAttributes instantiates a new SpansMetricCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricCreateAttributesWithDefaults

`func NewSpansMetricCreateAttributesWithDefaults() *SpansMetricCreateAttributes`

NewSpansMetricCreateAttributesWithDefaults instantiates a new SpansMetricCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *SpansMetricCreateAttributes) GetCompute() SpansMetricCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *SpansMetricCreateAttributes) GetComputeOk() (*SpansMetricCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *SpansMetricCreateAttributes) SetCompute(v SpansMetricCompute)`

SetCompute sets Compute field to given value.


### GetFilter

`func (o *SpansMetricCreateAttributes) GetFilter() SpansMetricFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *SpansMetricCreateAttributes) GetFilterOk() (*SpansMetricFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *SpansMetricCreateAttributes) SetFilter(v SpansMetricFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *SpansMetricCreateAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *SpansMetricCreateAttributes) GetGroupBy() []SpansMetricGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *SpansMetricCreateAttributes) GetGroupByOk() (*[]SpansMetricGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *SpansMetricCreateAttributes) SetGroupBy(v []SpansMetricGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *SpansMetricCreateAttributes) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


