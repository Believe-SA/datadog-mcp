# DowntimeScheduleCurrentDowntimeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | Pointer to **NullableTime** | The end of the current downtime. | [optional] 
**Start** | Pointer to **time.Time** | The start of the current downtime. | [optional] 

## Methods

### NewDowntimeScheduleCurrentDowntimeResponse

`func NewDowntimeScheduleCurrentDowntimeResponse() *DowntimeScheduleCurrentDowntimeResponse`

NewDowntimeScheduleCurrentDowntimeResponse instantiates a new DowntimeScheduleCurrentDowntimeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleCurrentDowntimeResponseWithDefaults

`func NewDowntimeScheduleCurrentDowntimeResponseWithDefaults() *DowntimeScheduleCurrentDowntimeResponse`

NewDowntimeScheduleCurrentDowntimeResponseWithDefaults instantiates a new DowntimeScheduleCurrentDowntimeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *DowntimeScheduleCurrentDowntimeResponse) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *DowntimeScheduleCurrentDowntimeResponse) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *DowntimeScheduleCurrentDowntimeResponse) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *DowntimeScheduleCurrentDowntimeResponse) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### SetEndNil

`func (o *DowntimeScheduleCurrentDowntimeResponse) SetEndNil(b bool)`

 SetEndNil sets the value for End to be an explicit nil

### UnsetEnd
`func (o *DowntimeScheduleCurrentDowntimeResponse) UnsetEnd()`

UnsetEnd ensures that no value is present for End, not even an explicit nil
### GetStart

`func (o *DowntimeScheduleCurrentDowntimeResponse) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DowntimeScheduleCurrentDowntimeResponse) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DowntimeScheduleCurrentDowntimeResponse) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *DowntimeScheduleCurrentDowntimeResponse) HasStart() bool`

HasStart returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


