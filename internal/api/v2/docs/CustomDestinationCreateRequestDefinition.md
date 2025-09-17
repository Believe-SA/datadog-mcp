# CustomDestinationCreateRequestDefinition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**CustomDestinationCreateRequestAttributes**](CustomDestinationCreateRequestAttributes.md) |  | 
**Type** | [**CustomDestinationType**](CustomDestinationType.md) |  | [default to CUSTOM_DESTINATION]

## Methods

### NewCustomDestinationCreateRequestDefinition

`func NewCustomDestinationCreateRequestDefinition(attributes CustomDestinationCreateRequestAttributes, type_ CustomDestinationType, ) *CustomDestinationCreateRequestDefinition`

NewCustomDestinationCreateRequestDefinition instantiates a new CustomDestinationCreateRequestDefinition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationCreateRequestDefinitionWithDefaults

`func NewCustomDestinationCreateRequestDefinitionWithDefaults() *CustomDestinationCreateRequestDefinition`

NewCustomDestinationCreateRequestDefinitionWithDefaults instantiates a new CustomDestinationCreateRequestDefinition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CustomDestinationCreateRequestDefinition) GetAttributes() CustomDestinationCreateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CustomDestinationCreateRequestDefinition) GetAttributesOk() (*CustomDestinationCreateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CustomDestinationCreateRequestDefinition) SetAttributes(v CustomDestinationCreateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *CustomDestinationCreateRequestDefinition) GetType() CustomDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationCreateRequestDefinition) GetTypeOk() (*CustomDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationCreateRequestDefinition) SetType(v CustomDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


