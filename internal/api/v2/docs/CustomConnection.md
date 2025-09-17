# CustomConnection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CustomConnectionAttributes**](CustomConnectionAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the custom connection. | [optional] 
**Type** | Pointer to [**CustomConnectionType**](CustomConnectionType.md) |  | [optional] [default to CUSTOM_CONNECTIONS]

## Methods

### NewCustomConnection

`func NewCustomConnection() *CustomConnection`

NewCustomConnection instantiates a new CustomConnection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomConnectionWithDefaults

`func NewCustomConnectionWithDefaults() *CustomConnection`

NewCustomConnectionWithDefaults instantiates a new CustomConnection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CustomConnection) GetAttributes() CustomConnectionAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CustomConnection) GetAttributesOk() (*CustomConnectionAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CustomConnection) SetAttributes(v CustomConnectionAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CustomConnection) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CustomConnection) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CustomConnection) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CustomConnection) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CustomConnection) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CustomConnection) GetType() CustomConnectionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomConnection) GetTypeOk() (*CustomConnectionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomConnection) SetType(v CustomConnectionType)`

SetType sets Type field to given value.

### HasType

`func (o *CustomConnection) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


