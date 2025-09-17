# ShiftDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | Pointer to **time.Time** | The end time of the shift. | [optional] 
**Start** | Pointer to **time.Time** | The start time of the shift. | [optional] 

## Methods

### NewShiftDataAttributes

`func NewShiftDataAttributes() *ShiftDataAttributes`

NewShiftDataAttributes instantiates a new ShiftDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewShiftDataAttributesWithDefaults

`func NewShiftDataAttributesWithDefaults() *ShiftDataAttributes`

NewShiftDataAttributesWithDefaults instantiates a new ShiftDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *ShiftDataAttributes) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *ShiftDataAttributes) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *ShiftDataAttributes) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *ShiftDataAttributes) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### GetStart

`func (o *ShiftDataAttributes) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *ShiftDataAttributes) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *ShiftDataAttributes) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *ShiftDataAttributes) HasStart() bool`

HasStart returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


