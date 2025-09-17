# ScheduleUpdateRequestDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Layers** | [**[]ScheduleUpdateRequestDataAttributesLayersItems**](ScheduleUpdateRequestDataAttributesLayersItems.md) | The updated list of layers (rotations) for this schedule. | 
**Name** | **string** | A short name for the schedule. | 
**TimeZone** | **string** | The time zone used when interpreting rotation times. | 

## Methods

### NewScheduleUpdateRequestDataAttributes

`func NewScheduleUpdateRequestDataAttributes(layers []ScheduleUpdateRequestDataAttributesLayersItems, name string, timeZone string, ) *ScheduleUpdateRequestDataAttributes`

NewScheduleUpdateRequestDataAttributes instantiates a new ScheduleUpdateRequestDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleUpdateRequestDataAttributesWithDefaults

`func NewScheduleUpdateRequestDataAttributesWithDefaults() *ScheduleUpdateRequestDataAttributes`

NewScheduleUpdateRequestDataAttributesWithDefaults instantiates a new ScheduleUpdateRequestDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLayers

`func (o *ScheduleUpdateRequestDataAttributes) GetLayers() []ScheduleUpdateRequestDataAttributesLayersItems`

GetLayers returns the Layers field if non-nil, zero value otherwise.

### GetLayersOk

`func (o *ScheduleUpdateRequestDataAttributes) GetLayersOk() (*[]ScheduleUpdateRequestDataAttributesLayersItems, bool)`

GetLayersOk returns a tuple with the Layers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayers

`func (o *ScheduleUpdateRequestDataAttributes) SetLayers(v []ScheduleUpdateRequestDataAttributesLayersItems)`

SetLayers sets Layers field to given value.


### GetName

`func (o *ScheduleUpdateRequestDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ScheduleUpdateRequestDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ScheduleUpdateRequestDataAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetTimeZone

`func (o *ScheduleUpdateRequestDataAttributes) GetTimeZone() string`

GetTimeZone returns the TimeZone field if non-nil, zero value otherwise.

### GetTimeZoneOk

`func (o *ScheduleUpdateRequestDataAttributes) GetTimeZoneOk() (*string, bool)`

GetTimeZoneOk returns a tuple with the TimeZone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeZone

`func (o *ScheduleUpdateRequestDataAttributes) SetTimeZone(v string)`

SetTimeZone sets TimeZone field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


