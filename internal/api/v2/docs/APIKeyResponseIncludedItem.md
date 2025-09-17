# APIKeyResponseIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**LeakedKeyAttributes**](LeakedKeyAttributes.md) |  | 
**Id** | **string** | The LeakedKey id. | 
**Relationships** | Pointer to [**UserResponseRelationships**](UserResponseRelationships.md) |  | [optional] 
**Type** | [**LeakedKeyType**](LeakedKeyType.md) |  | [default to LEAKED_KEYS]

## Methods

### NewAPIKeyResponseIncludedItem

`func NewAPIKeyResponseIncludedItem(attributes LeakedKeyAttributes, id string, type_ LeakedKeyType, ) *APIKeyResponseIncludedItem`

NewAPIKeyResponseIncludedItem instantiates a new APIKeyResponseIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIKeyResponseIncludedItemWithDefaults

`func NewAPIKeyResponseIncludedItemWithDefaults() *APIKeyResponseIncludedItem`

NewAPIKeyResponseIncludedItemWithDefaults instantiates a new APIKeyResponseIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *APIKeyResponseIncludedItem) GetAttributes() LeakedKeyAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *APIKeyResponseIncludedItem) GetAttributesOk() (*LeakedKeyAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *APIKeyResponseIncludedItem) SetAttributes(v LeakedKeyAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *APIKeyResponseIncludedItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIKeyResponseIncludedItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIKeyResponseIncludedItem) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *APIKeyResponseIncludedItem) GetRelationships() UserResponseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *APIKeyResponseIncludedItem) GetRelationshipsOk() (*UserResponseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *APIKeyResponseIncludedItem) SetRelationships(v UserResponseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *APIKeyResponseIncludedItem) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *APIKeyResponseIncludedItem) GetType() LeakedKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *APIKeyResponseIncludedItem) GetTypeOk() (*LeakedKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *APIKeyResponseIncludedItem) SetType(v LeakedKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


