# EntityResponseIncludedOncall

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EntityResponseIncludedRelatedOncallAttributes**](EntityResponseIncludedRelatedOncallAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Oncall ID. | [optional] 
**Type** | Pointer to [**EntityResponseIncludedOncallType**](EntityResponseIncludedOncallType.md) |  | [optional] 

## Methods

### NewEntityResponseIncludedOncall

`func NewEntityResponseIncludedOncall() *EntityResponseIncludedOncall`

NewEntityResponseIncludedOncall instantiates a new EntityResponseIncludedOncall object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityResponseIncludedOncallWithDefaults

`func NewEntityResponseIncludedOncallWithDefaults() *EntityResponseIncludedOncall`

NewEntityResponseIncludedOncallWithDefaults instantiates a new EntityResponseIncludedOncall object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EntityResponseIncludedOncall) GetAttributes() EntityResponseIncludedRelatedOncallAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EntityResponseIncludedOncall) GetAttributesOk() (*EntityResponseIncludedRelatedOncallAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EntityResponseIncludedOncall) SetAttributes(v EntityResponseIncludedRelatedOncallAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EntityResponseIncludedOncall) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *EntityResponseIncludedOncall) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EntityResponseIncludedOncall) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EntityResponseIncludedOncall) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EntityResponseIncludedOncall) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *EntityResponseIncludedOncall) GetType() EntityResponseIncludedOncallType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityResponseIncludedOncall) GetTypeOk() (*EntityResponseIncludedOncallType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityResponseIncludedOncall) SetType(v EntityResponseIncludedOncallType)`

SetType sets Type field to given value.

### HasType

`func (o *EntityResponseIncludedOncall) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


