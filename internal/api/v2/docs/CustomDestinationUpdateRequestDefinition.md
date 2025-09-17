# CustomDestinationUpdateRequestDefinition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CustomDestinationUpdateRequestAttributes**](CustomDestinationUpdateRequestAttributes.md) |  | [optional] 
**Id** | **string** | The custom destination ID. | 
**Type** | [**CustomDestinationType**](CustomDestinationType.md) |  | [default to CUSTOM_DESTINATION]

## Methods

### NewCustomDestinationUpdateRequestDefinition

`func NewCustomDestinationUpdateRequestDefinition(id string, type_ CustomDestinationType, ) *CustomDestinationUpdateRequestDefinition`

NewCustomDestinationUpdateRequestDefinition instantiates a new CustomDestinationUpdateRequestDefinition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationUpdateRequestDefinitionWithDefaults

`func NewCustomDestinationUpdateRequestDefinitionWithDefaults() *CustomDestinationUpdateRequestDefinition`

NewCustomDestinationUpdateRequestDefinitionWithDefaults instantiates a new CustomDestinationUpdateRequestDefinition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CustomDestinationUpdateRequestDefinition) GetAttributes() CustomDestinationUpdateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CustomDestinationUpdateRequestDefinition) GetAttributesOk() (*CustomDestinationUpdateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CustomDestinationUpdateRequestDefinition) SetAttributes(v CustomDestinationUpdateRequestAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CustomDestinationUpdateRequestDefinition) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CustomDestinationUpdateRequestDefinition) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CustomDestinationUpdateRequestDefinition) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CustomDestinationUpdateRequestDefinition) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *CustomDestinationUpdateRequestDefinition) GetType() CustomDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationUpdateRequestDefinition) GetTypeOk() (*CustomDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationUpdateRequestDefinition) SetType(v CustomDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


