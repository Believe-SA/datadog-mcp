# RumMetricUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | Pointer to [**RumMetricUpdateCompute**](RumMetricUpdateCompute.md) |  | [optional] 
**Filter** | Pointer to [**RumMetricFilter**](RumMetricFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]RumMetricGroupBy**](RumMetricGroupBy.md) | The rules for the group by. | [optional] 

## Methods

### NewRumMetricUpdateAttributes

`func NewRumMetricUpdateAttributes() *RumMetricUpdateAttributes`

NewRumMetricUpdateAttributes instantiates a new RumMetricUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricUpdateAttributesWithDefaults

`func NewRumMetricUpdateAttributesWithDefaults() *RumMetricUpdateAttributes`

NewRumMetricUpdateAttributesWithDefaults instantiates a new RumMetricUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *RumMetricUpdateAttributes) GetCompute() RumMetricUpdateCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *RumMetricUpdateAttributes) GetComputeOk() (*RumMetricUpdateCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *RumMetricUpdateAttributes) SetCompute(v RumMetricUpdateCompute)`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *RumMetricUpdateAttributes) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetFilter

`func (o *RumMetricUpdateAttributes) GetFilter() RumMetricFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *RumMetricUpdateAttributes) GetFilterOk() (*RumMetricFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *RumMetricUpdateAttributes) SetFilter(v RumMetricFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *RumMetricUpdateAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *RumMetricUpdateAttributes) GetGroupBy() []RumMetricGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *RumMetricUpdateAttributes) GetGroupByOk() (*[]RumMetricGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *RumMetricUpdateAttributes) SetGroupBy(v []RumMetricGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *RumMetricUpdateAttributes) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


