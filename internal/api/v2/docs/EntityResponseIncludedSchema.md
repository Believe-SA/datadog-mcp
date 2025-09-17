# EntityResponseIncludedSchema

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EntityResponseIncludedSchemaAttributes**](EntityResponseIncludedSchemaAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Entity ID. | [optional] 
**Type** | Pointer to [**EntityResponseIncludedSchemaType**](EntityResponseIncludedSchemaType.md) |  | [optional] 

## Methods

### NewEntityResponseIncludedSchema

`func NewEntityResponseIncludedSchema() *EntityResponseIncludedSchema`

NewEntityResponseIncludedSchema instantiates a new EntityResponseIncludedSchema object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityResponseIncludedSchemaWithDefaults

`func NewEntityResponseIncludedSchemaWithDefaults() *EntityResponseIncludedSchema`

NewEntityResponseIncludedSchemaWithDefaults instantiates a new EntityResponseIncludedSchema object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EntityResponseIncludedSchema) GetAttributes() EntityResponseIncludedSchemaAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EntityResponseIncludedSchema) GetAttributesOk() (*EntityResponseIncludedSchemaAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EntityResponseIncludedSchema) SetAttributes(v EntityResponseIncludedSchemaAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EntityResponseIncludedSchema) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *EntityResponseIncludedSchema) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EntityResponseIncludedSchema) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EntityResponseIncludedSchema) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EntityResponseIncludedSchema) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *EntityResponseIncludedSchema) GetType() EntityResponseIncludedSchemaType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityResponseIncludedSchema) GetTypeOk() (*EntityResponseIncludedSchemaType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityResponseIncludedSchema) SetType(v EntityResponseIncludedSchemaType)`

SetType sets Type field to given value.

### HasType

`func (o *EntityResponseIncludedSchema) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


