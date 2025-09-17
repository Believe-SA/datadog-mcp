# DORAEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to **map[string]interface{}** | The attributes of the event. | [optional] 
**Id** | Pointer to **string** | The ID of the event. | [optional] 
**Type** | Pointer to **string** | The type of the event. | [optional] 

## Methods

### NewDORAEvent

`func NewDORAEvent() *DORAEvent`

NewDORAEvent instantiates a new DORAEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDORAEventWithDefaults

`func NewDORAEventWithDefaults() *DORAEvent`

NewDORAEventWithDefaults instantiates a new DORAEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DORAEvent) GetAttributes() map[string]interface{}`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DORAEvent) GetAttributesOk() (*map[string]interface{}, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DORAEvent) SetAttributes(v map[string]interface{})`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *DORAEvent) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *DORAEvent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DORAEvent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DORAEvent) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DORAEvent) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *DORAEvent) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DORAEvent) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DORAEvent) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *DORAEvent) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


