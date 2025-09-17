# ListAppsResponseDataItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ListAppsResponseDataItemsAttributes**](ListAppsResponseDataItemsAttributes.md) |  | 
**Id** | **string** | The ID of the app. | 
**Meta** | Pointer to [**AppMeta**](AppMeta.md) |  | [optional] 
**Relationships** | Pointer to [**ListAppsResponseDataItemsRelationships**](ListAppsResponseDataItemsRelationships.md) |  | [optional] 
**Type** | [**AppDefinitionType**](AppDefinitionType.md) |  | [default to APPDEFINITIONS]

## Methods

### NewListAppsResponseDataItems

`func NewListAppsResponseDataItems(attributes ListAppsResponseDataItemsAttributes, id string, type_ AppDefinitionType, ) *ListAppsResponseDataItems`

NewListAppsResponseDataItems instantiates a new ListAppsResponseDataItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAppsResponseDataItemsWithDefaults

`func NewListAppsResponseDataItemsWithDefaults() *ListAppsResponseDataItems`

NewListAppsResponseDataItemsWithDefaults instantiates a new ListAppsResponseDataItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ListAppsResponseDataItems) GetAttributes() ListAppsResponseDataItemsAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ListAppsResponseDataItems) GetAttributesOk() (*ListAppsResponseDataItemsAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ListAppsResponseDataItems) SetAttributes(v ListAppsResponseDataItemsAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *ListAppsResponseDataItems) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ListAppsResponseDataItems) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ListAppsResponseDataItems) SetId(v string)`

SetId sets Id field to given value.


### GetMeta

`func (o *ListAppsResponseDataItems) GetMeta() AppMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListAppsResponseDataItems) GetMetaOk() (*AppMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListAppsResponseDataItems) SetMeta(v AppMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListAppsResponseDataItems) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetRelationships

`func (o *ListAppsResponseDataItems) GetRelationships() ListAppsResponseDataItemsRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ListAppsResponseDataItems) GetRelationshipsOk() (*ListAppsResponseDataItemsRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ListAppsResponseDataItems) SetRelationships(v ListAppsResponseDataItemsRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ListAppsResponseDataItems) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *ListAppsResponseDataItems) GetType() AppDefinitionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ListAppsResponseDataItems) GetTypeOk() (*AppDefinitionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ListAppsResponseDataItems) SetType(v AppDefinitionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


