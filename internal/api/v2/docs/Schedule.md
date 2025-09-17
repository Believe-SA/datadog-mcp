# Schedule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**ScheduleData**](ScheduleData.md) |  | [optional] 
**Included** | Pointer to [**[]ScheduleDataIncludedItem**](ScheduleDataIncludedItem.md) | Any additional resources related to this schedule, such as teams and layers. | [optional] 

## Methods

### NewSchedule

`func NewSchedule() *Schedule`

NewSchedule instantiates a new Schedule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleWithDefaults

`func NewScheduleWithDefaults() *Schedule`

NewScheduleWithDefaults instantiates a new Schedule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *Schedule) GetData() ScheduleData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *Schedule) GetDataOk() (*ScheduleData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *Schedule) SetData(v ScheduleData)`

SetData sets Data field to given value.

### HasData

`func (o *Schedule) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *Schedule) GetIncluded() []ScheduleDataIncludedItem`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *Schedule) GetIncludedOk() (*[]ScheduleDataIncludedItem, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *Schedule) SetIncluded(v []ScheduleDataIncludedItem)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *Schedule) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


