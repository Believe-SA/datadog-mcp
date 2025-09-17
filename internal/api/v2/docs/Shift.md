# Shift

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**ShiftData**](ShiftData.md) |  | [optional] 
**Included** | Pointer to [**[]ScheduleUser**](ScheduleUser.md) | The &#x60;Shift&#x60; &#x60;included&#x60;. | [optional] 

## Methods

### NewShift

`func NewShift() *Shift`

NewShift instantiates a new Shift object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewShiftWithDefaults

`func NewShiftWithDefaults() *Shift`

NewShiftWithDefaults instantiates a new Shift object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *Shift) GetData() ShiftData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *Shift) GetDataOk() (*ShiftData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *Shift) SetData(v ShiftData)`

SetData sets Data field to given value.

### HasData

`func (o *Shift) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *Shift) GetIncluded() []ScheduleUser`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *Shift) GetIncludedOk() (*[]ScheduleUser, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *Shift) SetIncluded(v []ScheduleUser)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *Shift) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


