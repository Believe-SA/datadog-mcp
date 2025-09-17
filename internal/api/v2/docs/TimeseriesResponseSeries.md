# TimeseriesResponseSeries

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupTags** | Pointer to **[]string** | List of tags that apply to a single response value. | [optional] 
**QueryIndex** | Pointer to **int32** | The index of the query in the \&quot;formulas\&quot; array (or \&quot;queries\&quot; array if no \&quot;formulas\&quot; was specified). | [optional] 
**Unit** | Pointer to [**[]Unit**](Unit.md) | Detailed information about the unit. The first element describes the \&quot;primary unit\&quot; (for example, &#x60;bytes&#x60; in &#x60;bytes per second&#x60;). The second element describes the \&quot;per unit\&quot; (for example, &#x60;second&#x60; in &#x60;bytes per second&#x60;). If the second element is not present, the API returns null. | [optional] 

## Methods

### NewTimeseriesResponseSeries

`func NewTimeseriesResponseSeries() *TimeseriesResponseSeries`

NewTimeseriesResponseSeries instantiates a new TimeseriesResponseSeries object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimeseriesResponseSeriesWithDefaults

`func NewTimeseriesResponseSeriesWithDefaults() *TimeseriesResponseSeries`

NewTimeseriesResponseSeriesWithDefaults instantiates a new TimeseriesResponseSeries object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupTags

`func (o *TimeseriesResponseSeries) GetGroupTags() []string`

GetGroupTags returns the GroupTags field if non-nil, zero value otherwise.

### GetGroupTagsOk

`func (o *TimeseriesResponseSeries) GetGroupTagsOk() (*[]string, bool)`

GetGroupTagsOk returns a tuple with the GroupTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupTags

`func (o *TimeseriesResponseSeries) SetGroupTags(v []string)`

SetGroupTags sets GroupTags field to given value.

### HasGroupTags

`func (o *TimeseriesResponseSeries) HasGroupTags() bool`

HasGroupTags returns a boolean if a field has been set.

### GetQueryIndex

`func (o *TimeseriesResponseSeries) GetQueryIndex() int32`

GetQueryIndex returns the QueryIndex field if non-nil, zero value otherwise.

### GetQueryIndexOk

`func (o *TimeseriesResponseSeries) GetQueryIndexOk() (*int32, bool)`

GetQueryIndexOk returns a tuple with the QueryIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueryIndex

`func (o *TimeseriesResponseSeries) SetQueryIndex(v int32)`

SetQueryIndex sets QueryIndex field to given value.

### HasQueryIndex

`func (o *TimeseriesResponseSeries) HasQueryIndex() bool`

HasQueryIndex returns a boolean if a field has been set.

### GetUnit

`func (o *TimeseriesResponseSeries) GetUnit() []Unit`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *TimeseriesResponseSeries) GetUnitOk() (*[]Unit, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *TimeseriesResponseSeries) SetUnit(v []Unit)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *TimeseriesResponseSeries) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### SetUnitNil

`func (o *TimeseriesResponseSeries) SetUnitNil(b bool)`

 SetUnitNil sets the value for Unit to be an explicit nil

### UnsetUnit
`func (o *TimeseriesResponseSeries) UnsetUnit()`

UnsetUnit ensures that no value is present for Unit, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


