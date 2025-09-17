# RelationResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RelationAttributes**](RelationAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Relation ID. | [optional] 
**Meta** | Pointer to [**RelationMeta**](RelationMeta.md) |  | [optional] 
**Relationships** | Pointer to [**RelationRelationships**](RelationRelationships.md) |  | [optional] 
**Subtype** | Pointer to **string** | Relation subtype. | [optional] 
**Type** | Pointer to [**RelationResponseType**](RelationResponseType.md) |  | [optional] 

## Methods

### NewRelationResponse

`func NewRelationResponse() *RelationResponse`

NewRelationResponse instantiates a new RelationResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationResponseWithDefaults

`func NewRelationResponseWithDefaults() *RelationResponse`

NewRelationResponseWithDefaults instantiates a new RelationResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RelationResponse) GetAttributes() RelationAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RelationResponse) GetAttributesOk() (*RelationAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RelationResponse) SetAttributes(v RelationAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *RelationResponse) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *RelationResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RelationResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMeta

`func (o *RelationResponse) GetMeta() RelationMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *RelationResponse) GetMetaOk() (*RelationMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *RelationResponse) SetMeta(v RelationMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *RelationResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetRelationships

`func (o *RelationResponse) GetRelationships() RelationRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *RelationResponse) GetRelationshipsOk() (*RelationRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *RelationResponse) SetRelationships(v RelationRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *RelationResponse) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetSubtype

`func (o *RelationResponse) GetSubtype() string`

GetSubtype returns the Subtype field if non-nil, zero value otherwise.

### GetSubtypeOk

`func (o *RelationResponse) GetSubtypeOk() (*string, bool)`

GetSubtypeOk returns a tuple with the Subtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtype

`func (o *RelationResponse) SetSubtype(v string)`

SetSubtype sets Subtype field to given value.

### HasSubtype

`func (o *RelationResponse) HasSubtype() bool`

HasSubtype returns a boolean if a field has been set.

### GetType

`func (o *RelationResponse) GetType() RelationResponseType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationResponse) GetTypeOk() (*RelationResponseType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationResponse) SetType(v RelationResponseType)`

SetType sets Type field to given value.

### HasType

`func (o *RelationResponse) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


