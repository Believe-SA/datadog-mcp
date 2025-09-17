# IPAllowlistData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**IPAllowlistAttributes**](IPAllowlistAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique identifier of the org. | [optional] 
**Type** | [**IPAllowlistType**](IPAllowlistType.md) |  | [default to IP_ALLOWLIST]

## Methods

### NewIPAllowlistData

`func NewIPAllowlistData(type_ IPAllowlistType, ) *IPAllowlistData`

NewIPAllowlistData instantiates a new IPAllowlistData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAllowlistDataWithDefaults

`func NewIPAllowlistDataWithDefaults() *IPAllowlistData`

NewIPAllowlistDataWithDefaults instantiates a new IPAllowlistData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IPAllowlistData) GetAttributes() IPAllowlistAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IPAllowlistData) GetAttributesOk() (*IPAllowlistAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IPAllowlistData) SetAttributes(v IPAllowlistAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *IPAllowlistData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *IPAllowlistData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IPAllowlistData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IPAllowlistData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *IPAllowlistData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *IPAllowlistData) GetType() IPAllowlistType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IPAllowlistData) GetTypeOk() (*IPAllowlistType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IPAllowlistData) SetType(v IPAllowlistType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


