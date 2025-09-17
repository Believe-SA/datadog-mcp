# DowntimeScheduleOneTimeCreateUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | Pointer to **NullableTime** | ISO-8601 Datetime to end the downtime. Must include a UTC offset of zero. If not provided, the downtime continues forever. | [optional] 
**Start** | Pointer to **NullableTime** | ISO-8601 Datetime to start the downtime. Must include a UTC offset of zero. If not provided, the downtime starts the moment it is created. | [optional] 

## Methods

### NewDowntimeScheduleOneTimeCreateUpdateRequest

`func NewDowntimeScheduleOneTimeCreateUpdateRequest() *DowntimeScheduleOneTimeCreateUpdateRequest`

NewDowntimeScheduleOneTimeCreateUpdateRequest instantiates a new DowntimeScheduleOneTimeCreateUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleOneTimeCreateUpdateRequestWithDefaults

`func NewDowntimeScheduleOneTimeCreateUpdateRequestWithDefaults() *DowntimeScheduleOneTimeCreateUpdateRequest`

NewDowntimeScheduleOneTimeCreateUpdateRequestWithDefaults instantiates a new DowntimeScheduleOneTimeCreateUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### SetEndNil

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) SetEndNil(b bool)`

 SetEndNil sets the value for End to be an explicit nil

### UnsetEnd
`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) UnsetEnd()`

UnsetEnd ensures that no value is present for End, not even an explicit nil
### GetStart

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) HasStart() bool`

HasStart returns a boolean if a field has been set.

### SetStartNil

`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) SetStartNil(b bool)`

 SetStartNil sets the value for Start to be an explicit nil

### UnsetStart
`func (o *DowntimeScheduleOneTimeCreateUpdateRequest) UnsetStart()`

UnsetStart ensures that no value is present for Start, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


