# EntityV3APISpecInterface

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileRef** | Pointer to **string** | The reference to the API definition file. | [optional] 
**Definition** | Pointer to **map[string]interface{}** | The API definition. | [optional] 

## Methods

### NewEntityV3APISpecInterface

`func NewEntityV3APISpecInterface() *EntityV3APISpecInterface`

NewEntityV3APISpecInterface instantiates a new EntityV3APISpecInterface object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3APISpecInterfaceWithDefaults

`func NewEntityV3APISpecInterfaceWithDefaults() *EntityV3APISpecInterface`

NewEntityV3APISpecInterfaceWithDefaults instantiates a new EntityV3APISpecInterface object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileRef

`func (o *EntityV3APISpecInterface) GetFileRef() string`

GetFileRef returns the FileRef field if non-nil, zero value otherwise.

### GetFileRefOk

`func (o *EntityV3APISpecInterface) GetFileRefOk() (*string, bool)`

GetFileRefOk returns a tuple with the FileRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileRef

`func (o *EntityV3APISpecInterface) SetFileRef(v string)`

SetFileRef sets FileRef field to given value.

### HasFileRef

`func (o *EntityV3APISpecInterface) HasFileRef() bool`

HasFileRef returns a boolean if a field has been set.

### GetDefinition

`func (o *EntityV3APISpecInterface) GetDefinition() map[string]interface{}`

GetDefinition returns the Definition field if non-nil, zero value otherwise.

### GetDefinitionOk

`func (o *EntityV3APISpecInterface) GetDefinitionOk() (*map[string]interface{}, bool)`

GetDefinitionOk returns a tuple with the Definition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinition

`func (o *EntityV3APISpecInterface) SetDefinition(v map[string]interface{})`

SetDefinition sets Definition field to given value.

### HasDefinition

`func (o *EntityV3APISpecInterface) HasDefinition() bool`

HasDefinition returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


