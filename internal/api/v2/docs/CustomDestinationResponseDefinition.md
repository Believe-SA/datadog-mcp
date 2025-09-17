# CustomDestinationResponseDefinition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CustomDestinationResponseAttributes**](CustomDestinationResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The custom destination ID. | [optional] [readonly] 
**Type** | Pointer to [**CustomDestinationType**](CustomDestinationType.md) |  | [optional] [default to CUSTOM_DESTINATION]

## Methods

### NewCustomDestinationResponseDefinition

`func NewCustomDestinationResponseDefinition() *CustomDestinationResponseDefinition`

NewCustomDestinationResponseDefinition instantiates a new CustomDestinationResponseDefinition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationResponseDefinitionWithDefaults

`func NewCustomDestinationResponseDefinitionWithDefaults() *CustomDestinationResponseDefinition`

NewCustomDestinationResponseDefinitionWithDefaults instantiates a new CustomDestinationResponseDefinition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CustomDestinationResponseDefinition) GetAttributes() CustomDestinationResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CustomDestinationResponseDefinition) GetAttributesOk() (*CustomDestinationResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CustomDestinationResponseDefinition) SetAttributes(v CustomDestinationResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CustomDestinationResponseDefinition) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CustomDestinationResponseDefinition) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CustomDestinationResponseDefinition) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CustomDestinationResponseDefinition) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CustomDestinationResponseDefinition) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CustomDestinationResponseDefinition) GetType() CustomDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationResponseDefinition) GetTypeOk() (*CustomDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationResponseDefinition) SetType(v CustomDestinationType)`

SetType sets Type field to given value.

### HasType

`func (o *CustomDestinationResponseDefinition) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


