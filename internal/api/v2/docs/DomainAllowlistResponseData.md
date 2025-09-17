# DomainAllowlistResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**DomainAllowlistResponseDataAttributes**](DomainAllowlistResponseDataAttributes.md) |  | [optional] 
**Id** | Pointer to **NullableString** | The unique identifier of the org. | [optional] 
**Type** | [**DomainAllowlistType**](DomainAllowlistType.md) |  | [default to DOMAIN_ALLOWLIST]

## Methods

### NewDomainAllowlistResponseData

`func NewDomainAllowlistResponseData(type_ DomainAllowlistType, ) *DomainAllowlistResponseData`

NewDomainAllowlistResponseData instantiates a new DomainAllowlistResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainAllowlistResponseDataWithDefaults

`func NewDomainAllowlistResponseDataWithDefaults() *DomainAllowlistResponseData`

NewDomainAllowlistResponseDataWithDefaults instantiates a new DomainAllowlistResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DomainAllowlistResponseData) GetAttributes() DomainAllowlistResponseDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DomainAllowlistResponseData) GetAttributesOk() (*DomainAllowlistResponseDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DomainAllowlistResponseData) SetAttributes(v DomainAllowlistResponseDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *DomainAllowlistResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *DomainAllowlistResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DomainAllowlistResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DomainAllowlistResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DomainAllowlistResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *DomainAllowlistResponseData) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *DomainAllowlistResponseData) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetType

`func (o *DomainAllowlistResponseData) GetType() DomainAllowlistType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DomainAllowlistResponseData) GetTypeOk() (*DomainAllowlistType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DomainAllowlistResponseData) SetType(v DomainAllowlistType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


