# RumMetricResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | Pointer to [**RumMetricResponseCompute**](RumMetricResponseCompute.md) |  | [optional] 
**EventType** | Pointer to [**RumMetricEventType**](RumMetricEventType.md) |  | [optional] 
**Filter** | Pointer to [**RumMetricResponseFilter**](RumMetricResponseFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]RumMetricResponseGroupBy**](RumMetricResponseGroupBy.md) | The rules for the group by. | [optional] 
**Uniqueness** | Pointer to [**RumMetricResponseUniqueness**](RumMetricResponseUniqueness.md) |  | [optional] 

## Methods

### NewRumMetricResponseAttributes

`func NewRumMetricResponseAttributes() *RumMetricResponseAttributes`

NewRumMetricResponseAttributes instantiates a new RumMetricResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricResponseAttributesWithDefaults

`func NewRumMetricResponseAttributesWithDefaults() *RumMetricResponseAttributes`

NewRumMetricResponseAttributesWithDefaults instantiates a new RumMetricResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *RumMetricResponseAttributes) GetCompute() RumMetricResponseCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *RumMetricResponseAttributes) GetComputeOk() (*RumMetricResponseCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *RumMetricResponseAttributes) SetCompute(v RumMetricResponseCompute)`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *RumMetricResponseAttributes) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetEventType

`func (o *RumMetricResponseAttributes) GetEventType() RumMetricEventType`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *RumMetricResponseAttributes) GetEventTypeOk() (*RumMetricEventType, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *RumMetricResponseAttributes) SetEventType(v RumMetricEventType)`

SetEventType sets EventType field to given value.

### HasEventType

`func (o *RumMetricResponseAttributes) HasEventType() bool`

HasEventType returns a boolean if a field has been set.

### GetFilter

`func (o *RumMetricResponseAttributes) GetFilter() RumMetricResponseFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *RumMetricResponseAttributes) GetFilterOk() (*RumMetricResponseFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *RumMetricResponseAttributes) SetFilter(v RumMetricResponseFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *RumMetricResponseAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *RumMetricResponseAttributes) GetGroupBy() []RumMetricResponseGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *RumMetricResponseAttributes) GetGroupByOk() (*[]RumMetricResponseGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *RumMetricResponseAttributes) SetGroupBy(v []RumMetricResponseGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *RumMetricResponseAttributes) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetUniqueness

`func (o *RumMetricResponseAttributes) GetUniqueness() RumMetricResponseUniqueness`

GetUniqueness returns the Uniqueness field if non-nil, zero value otherwise.

### GetUniquenessOk

`func (o *RumMetricResponseAttributes) GetUniquenessOk() (*RumMetricResponseUniqueness, bool)`

GetUniquenessOk returns a tuple with the Uniqueness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUniqueness

`func (o *RumMetricResponseAttributes) SetUniqueness(v RumMetricResponseUniqueness)`

SetUniqueness sets Uniqueness field to given value.

### HasUniqueness

`func (o *RumMetricResponseAttributes) HasUniqueness() bool`

HasUniqueness returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


