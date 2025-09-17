# ScheduleCreateRequestDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Layers** | [**[]ScheduleCreateRequestDataAttributesLayersItems**](ScheduleCreateRequestDataAttributesLayersItems.md) | The layers of On-Call coverage that define rotation intervals and restrictions. | 
**Name** | **string** | A human-readable name for the new schedule. | 
**TimeZone** | **string** | The time zone in which the schedule is defined. | 

## Methods

### NewScheduleCreateRequestDataAttributes

`func NewScheduleCreateRequestDataAttributes(layers []ScheduleCreateRequestDataAttributesLayersItems, name string, timeZone string, ) *ScheduleCreateRequestDataAttributes`

NewScheduleCreateRequestDataAttributes instantiates a new ScheduleCreateRequestDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleCreateRequestDataAttributesWithDefaults

`func NewScheduleCreateRequestDataAttributesWithDefaults() *ScheduleCreateRequestDataAttributes`

NewScheduleCreateRequestDataAttributesWithDefaults instantiates a new ScheduleCreateRequestDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLayers

`func (o *ScheduleCreateRequestDataAttributes) GetLayers() []ScheduleCreateRequestDataAttributesLayersItems`

GetLayers returns the Layers field if non-nil, zero value otherwise.

### GetLayersOk

`func (o *ScheduleCreateRequestDataAttributes) GetLayersOk() (*[]ScheduleCreateRequestDataAttributesLayersItems, bool)`

GetLayersOk returns a tuple with the Layers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayers

`func (o *ScheduleCreateRequestDataAttributes) SetLayers(v []ScheduleCreateRequestDataAttributesLayersItems)`

SetLayers sets Layers field to given value.


### GetName

`func (o *ScheduleCreateRequestDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ScheduleCreateRequestDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ScheduleCreateRequestDataAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetTimeZone

`func (o *ScheduleCreateRequestDataAttributes) GetTimeZone() string`

GetTimeZone returns the TimeZone field if non-nil, zero value otherwise.

### GetTimeZoneOk

`func (o *ScheduleCreateRequestDataAttributes) GetTimeZoneOk() (*string, bool)`

GetTimeZoneOk returns a tuple with the TimeZone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeZone

`func (o *ScheduleCreateRequestDataAttributes) SetTimeZone(v string)`

SetTimeZone sets TimeZone field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


