# TimeRestriction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EndDay** | Pointer to [**Weekday**](Weekday.md) |  | [optional] 
**EndTime** | Pointer to **string** | Specifies the ending time for this restriction. | [optional] 
**StartDay** | Pointer to [**Weekday**](Weekday.md) |  | [optional] 
**StartTime** | Pointer to **string** | Specifies the starting time for this restriction. | [optional] 

## Methods

### NewTimeRestriction

`func NewTimeRestriction() *TimeRestriction`

NewTimeRestriction instantiates a new TimeRestriction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimeRestrictionWithDefaults

`func NewTimeRestrictionWithDefaults() *TimeRestriction`

NewTimeRestrictionWithDefaults instantiates a new TimeRestriction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndDay

`func (o *TimeRestriction) GetEndDay() Weekday`

GetEndDay returns the EndDay field if non-nil, zero value otherwise.

### GetEndDayOk

`func (o *TimeRestriction) GetEndDayOk() (*Weekday, bool)`

GetEndDayOk returns a tuple with the EndDay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDay

`func (o *TimeRestriction) SetEndDay(v Weekday)`

SetEndDay sets EndDay field to given value.

### HasEndDay

`func (o *TimeRestriction) HasEndDay() bool`

HasEndDay returns a boolean if a field has been set.

### GetEndTime

`func (o *TimeRestriction) GetEndTime() string`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *TimeRestriction) GetEndTimeOk() (*string, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *TimeRestriction) SetEndTime(v string)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *TimeRestriction) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetStartDay

`func (o *TimeRestriction) GetStartDay() Weekday`

GetStartDay returns the StartDay field if non-nil, zero value otherwise.

### GetStartDayOk

`func (o *TimeRestriction) GetStartDayOk() (*Weekday, bool)`

GetStartDayOk returns a tuple with the StartDay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDay

`func (o *TimeRestriction) SetStartDay(v Weekday)`

SetStartDay sets StartDay field to given value.

### HasStartDay

`func (o *TimeRestriction) HasStartDay() bool`

HasStartDay returns a boolean if a field has been set.

### GetStartTime

`func (o *TimeRestriction) GetStartTime() string`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *TimeRestriction) GetStartTimeOk() (*string, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *TimeRestriction) SetStartTime(v string)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *TimeRestriction) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


