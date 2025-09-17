# CIAppEventAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to **map[string]interface{}** | JSON object of attributes from CI Visibility test events. | [optional] 
**Tags** | Pointer to **[]string** | Array of tags associated with your event. | [optional] 
**TestLevel** | Pointer to [**CIAppTestLevel**](CIAppTestLevel.md) |  | [optional] 

## Methods

### NewCIAppEventAttributes

`func NewCIAppEventAttributes() *CIAppEventAttributes`

NewCIAppEventAttributes instantiates a new CIAppEventAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppEventAttributesWithDefaults

`func NewCIAppEventAttributesWithDefaults() *CIAppEventAttributes`

NewCIAppEventAttributesWithDefaults instantiates a new CIAppEventAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CIAppEventAttributes) GetAttributes() map[string]interface{}`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CIAppEventAttributes) GetAttributesOk() (*map[string]interface{}, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CIAppEventAttributes) SetAttributes(v map[string]interface{})`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CIAppEventAttributes) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetTags

`func (o *CIAppEventAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppEventAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppEventAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppEventAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTestLevel

`func (o *CIAppEventAttributes) GetTestLevel() CIAppTestLevel`

GetTestLevel returns the TestLevel field if non-nil, zero value otherwise.

### GetTestLevelOk

`func (o *CIAppEventAttributes) GetTestLevelOk() (*CIAppTestLevel, bool)`

GetTestLevelOk returns a tuple with the TestLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestLevel

`func (o *CIAppEventAttributes) SetTestLevel(v CIAppTestLevel)`

SetTestLevel sets TestLevel field to given value.

### HasTestLevel

`func (o *CIAppEventAttributes) HasTestLevel() bool`

HasTestLevel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


