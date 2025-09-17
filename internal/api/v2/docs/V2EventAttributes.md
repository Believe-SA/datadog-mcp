# V2EventAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**V2EventAttributesAttributes**](V2EventAttributesAttributes.md) |  | [optional] 
**Message** | Pointer to **string** | Free-form text associated with the event. | [optional] 
**Tags** | Pointer to **[]string** | A list of tags associated with the event. | [optional] 
**Timestamp** | Pointer to **string** | Timestamp when the event occurred. | [optional] 

## Methods

### NewV2EventAttributes

`func NewV2EventAttributes() *V2EventAttributes`

NewV2EventAttributes instantiates a new V2EventAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewV2EventAttributesWithDefaults

`func NewV2EventAttributesWithDefaults() *V2EventAttributes`

NewV2EventAttributesWithDefaults instantiates a new V2EventAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *V2EventAttributes) GetAttributes() V2EventAttributesAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *V2EventAttributes) GetAttributesOk() (*V2EventAttributesAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *V2EventAttributes) SetAttributes(v V2EventAttributesAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *V2EventAttributes) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetMessage

`func (o *V2EventAttributes) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *V2EventAttributes) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *V2EventAttributes) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *V2EventAttributes) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetTags

`func (o *V2EventAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *V2EventAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *V2EventAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *V2EventAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTimestamp

`func (o *V2EventAttributes) GetTimestamp() string`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *V2EventAttributes) GetTimestampOk() (*string, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *V2EventAttributes) SetTimestamp(v string)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *V2EventAttributes) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


