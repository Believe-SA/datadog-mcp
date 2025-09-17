# DowntimeScheduleOneTimeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | Pointer to **NullableTime** | ISO-8601 Datetime to end the downtime. | [optional] 
**Start** | **time.Time** | ISO-8601 Datetime to start the downtime. | 

## Methods

### NewDowntimeScheduleOneTimeResponse

`func NewDowntimeScheduleOneTimeResponse(start time.Time, ) *DowntimeScheduleOneTimeResponse`

NewDowntimeScheduleOneTimeResponse instantiates a new DowntimeScheduleOneTimeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleOneTimeResponseWithDefaults

`func NewDowntimeScheduleOneTimeResponseWithDefaults() *DowntimeScheduleOneTimeResponse`

NewDowntimeScheduleOneTimeResponseWithDefaults instantiates a new DowntimeScheduleOneTimeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *DowntimeScheduleOneTimeResponse) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *DowntimeScheduleOneTimeResponse) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *DowntimeScheduleOneTimeResponse) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *DowntimeScheduleOneTimeResponse) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### SetEndNil

`func (o *DowntimeScheduleOneTimeResponse) SetEndNil(b bool)`

 SetEndNil sets the value for End to be an explicit nil

### UnsetEnd
`func (o *DowntimeScheduleOneTimeResponse) UnsetEnd()`

UnsetEnd ensures that no value is present for End, not even an explicit nil
### GetStart

`func (o *DowntimeScheduleOneTimeResponse) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DowntimeScheduleOneTimeResponse) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DowntimeScheduleOneTimeResponse) SetStart(v time.Time)`

SetStart sets Start field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


