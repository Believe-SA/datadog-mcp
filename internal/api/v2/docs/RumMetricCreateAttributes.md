# RumMetricCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | [**RumMetricCompute**](RumMetricCompute.md) |  | 
**EventType** | [**RumMetricEventType**](RumMetricEventType.md) |  | 
**Filter** | Pointer to [**RumMetricFilter**](RumMetricFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]RumMetricGroupBy**](RumMetricGroupBy.md) | The rules for the group by. | [optional] 
**Uniqueness** | Pointer to [**RumMetricUniqueness**](RumMetricUniqueness.md) |  | [optional] 

## Methods

### NewRumMetricCreateAttributes

`func NewRumMetricCreateAttributes(compute RumMetricCompute, eventType RumMetricEventType, ) *RumMetricCreateAttributes`

NewRumMetricCreateAttributes instantiates a new RumMetricCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricCreateAttributesWithDefaults

`func NewRumMetricCreateAttributesWithDefaults() *RumMetricCreateAttributes`

NewRumMetricCreateAttributesWithDefaults instantiates a new RumMetricCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *RumMetricCreateAttributes) GetCompute() RumMetricCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *RumMetricCreateAttributes) GetComputeOk() (*RumMetricCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *RumMetricCreateAttributes) SetCompute(v RumMetricCompute)`

SetCompute sets Compute field to given value.


### GetEventType

`func (o *RumMetricCreateAttributes) GetEventType() RumMetricEventType`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *RumMetricCreateAttributes) GetEventTypeOk() (*RumMetricEventType, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *RumMetricCreateAttributes) SetEventType(v RumMetricEventType)`

SetEventType sets EventType field to given value.


### GetFilter

`func (o *RumMetricCreateAttributes) GetFilter() RumMetricFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *RumMetricCreateAttributes) GetFilterOk() (*RumMetricFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *RumMetricCreateAttributes) SetFilter(v RumMetricFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *RumMetricCreateAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *RumMetricCreateAttributes) GetGroupBy() []RumMetricGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *RumMetricCreateAttributes) GetGroupByOk() (*[]RumMetricGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *RumMetricCreateAttributes) SetGroupBy(v []RumMetricGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *RumMetricCreateAttributes) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetUniqueness

`func (o *RumMetricCreateAttributes) GetUniqueness() RumMetricUniqueness`

GetUniqueness returns the Uniqueness field if non-nil, zero value otherwise.

### GetUniquenessOk

`func (o *RumMetricCreateAttributes) GetUniquenessOk() (*RumMetricUniqueness, bool)`

GetUniquenessOk returns a tuple with the Uniqueness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUniqueness

`func (o *RumMetricCreateAttributes) SetUniqueness(v RumMetricUniqueness)`

SetUniqueness sets Uniqueness field to given value.

### HasUniqueness

`func (o *RumMetricCreateAttributes) HasUniqueness() bool`

HasUniqueness returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


