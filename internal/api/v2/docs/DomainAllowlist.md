# DomainAllowlist

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**DomainAllowlistAttributes**](DomainAllowlistAttributes.md) |  | [optional] 
**Id** | Pointer to **NullableString** | The unique identifier of the org. | [optional] 
**Type** | [**DomainAllowlistType**](DomainAllowlistType.md) |  | [default to DOMAIN_ALLOWLIST]

## Methods

### NewDomainAllowlist

`func NewDomainAllowlist(type_ DomainAllowlistType, ) *DomainAllowlist`

NewDomainAllowlist instantiates a new DomainAllowlist object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainAllowlistWithDefaults

`func NewDomainAllowlistWithDefaults() *DomainAllowlist`

NewDomainAllowlistWithDefaults instantiates a new DomainAllowlist object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DomainAllowlist) GetAttributes() DomainAllowlistAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DomainAllowlist) GetAttributesOk() (*DomainAllowlistAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DomainAllowlist) SetAttributes(v DomainAllowlistAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *DomainAllowlist) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *DomainAllowlist) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DomainAllowlist) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DomainAllowlist) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DomainAllowlist) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *DomainAllowlist) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *DomainAllowlist) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetType

`func (o *DomainAllowlist) GetType() DomainAllowlistType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DomainAllowlist) GetTypeOk() (*DomainAllowlistType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DomainAllowlist) SetType(v DomainAllowlistType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


