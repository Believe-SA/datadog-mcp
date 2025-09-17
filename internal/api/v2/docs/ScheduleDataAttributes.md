# ScheduleDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | A short name for the schedule. | [optional] 
**TimeZone** | Pointer to **string** | The time zone in which this schedule operates. | [optional] 

## Methods

### NewScheduleDataAttributes

`func NewScheduleDataAttributes() *ScheduleDataAttributes`

NewScheduleDataAttributes instantiates a new ScheduleDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleDataAttributesWithDefaults

`func NewScheduleDataAttributesWithDefaults() *ScheduleDataAttributes`

NewScheduleDataAttributesWithDefaults instantiates a new ScheduleDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ScheduleDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ScheduleDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ScheduleDataAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ScheduleDataAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetTimeZone

`func (o *ScheduleDataAttributes) GetTimeZone() string`

GetTimeZone returns the TimeZone field if non-nil, zero value otherwise.

### GetTimeZoneOk

`func (o *ScheduleDataAttributes) GetTimeZoneOk() (*string, bool)`

GetTimeZoneOk returns a tuple with the TimeZone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeZone

`func (o *ScheduleDataAttributes) SetTimeZone(v string)`

SetTimeZone sets TimeZone field to given value.

### HasTimeZone

`func (o *ScheduleDataAttributes) HasTimeZone() bool`

HasTimeZone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


