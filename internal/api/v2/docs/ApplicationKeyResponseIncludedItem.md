# ApplicationKeyResponseIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**LeakedKeyAttributes**](LeakedKeyAttributes.md) |  | 
**Id** | **string** | The LeakedKey id. | 
**Relationships** | Pointer to [**RoleResponseRelationships**](RoleResponseRelationships.md) |  | [optional] 
**Type** | [**LeakedKeyType**](LeakedKeyType.md) |  | [default to LEAKED_KEYS]

## Methods

### NewApplicationKeyResponseIncludedItem

`func NewApplicationKeyResponseIncludedItem(attributes LeakedKeyAttributes, id string, type_ LeakedKeyType, ) *ApplicationKeyResponseIncludedItem`

NewApplicationKeyResponseIncludedItem instantiates a new ApplicationKeyResponseIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationKeyResponseIncludedItemWithDefaults

`func NewApplicationKeyResponseIncludedItemWithDefaults() *ApplicationKeyResponseIncludedItem`

NewApplicationKeyResponseIncludedItemWithDefaults instantiates a new ApplicationKeyResponseIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ApplicationKeyResponseIncludedItem) GetAttributes() LeakedKeyAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ApplicationKeyResponseIncludedItem) GetAttributesOk() (*LeakedKeyAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ApplicationKeyResponseIncludedItem) SetAttributes(v LeakedKeyAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *ApplicationKeyResponseIncludedItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApplicationKeyResponseIncludedItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApplicationKeyResponseIncludedItem) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *ApplicationKeyResponseIncludedItem) GetRelationships() RoleResponseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ApplicationKeyResponseIncludedItem) GetRelationshipsOk() (*RoleResponseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ApplicationKeyResponseIncludedItem) SetRelationships(v RoleResponseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ApplicationKeyResponseIncludedItem) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *ApplicationKeyResponseIncludedItem) GetType() LeakedKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApplicationKeyResponseIncludedItem) GetTypeOk() (*LeakedKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApplicationKeyResponseIncludedItem) SetType(v LeakedKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


