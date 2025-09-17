# EventResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EventAttributes**](EventAttributes.md) |  | [optional] 
**Message** | Pointer to **string** | The message of the event. | [optional] 
**Tags** | Pointer to **[]string** | An array of tags associated with the event. | [optional] 
**Timestamp** | Pointer to **time.Time** | The timestamp of the event. | [optional] 

## Methods

### NewEventResponseAttributes

`func NewEventResponseAttributes() *EventResponseAttributes`

NewEventResponseAttributes instantiates a new EventResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventResponseAttributesWithDefaults

`func NewEventResponseAttributesWithDefaults() *EventResponseAttributes`

NewEventResponseAttributesWithDefaults instantiates a new EventResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EventResponseAttributes) GetAttributes() EventAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EventResponseAttributes) GetAttributesOk() (*EventAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EventResponseAttributes) SetAttributes(v EventAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EventResponseAttributes) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetMessage

`func (o *EventResponseAttributes) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *EventResponseAttributes) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *EventResponseAttributes) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *EventResponseAttributes) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetTags

`func (o *EventResponseAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *EventResponseAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *EventResponseAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *EventResponseAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTimestamp

`func (o *EventResponseAttributes) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *EventResponseAttributes) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *EventResponseAttributes) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *EventResponseAttributes) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


