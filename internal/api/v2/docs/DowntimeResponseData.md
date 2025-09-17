# DowntimeResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**DowntimeResponseAttributes**](DowntimeResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The downtime ID. | [optional] 
**Relationships** | Pointer to [**DowntimeRelationships**](DowntimeRelationships.md) |  | [optional] 
**Type** | Pointer to [**DowntimeResourceType**](DowntimeResourceType.md) |  | [optional] [default to DOWNTIME]

## Methods

### NewDowntimeResponseData

`func NewDowntimeResponseData() *DowntimeResponseData`

NewDowntimeResponseData instantiates a new DowntimeResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeResponseDataWithDefaults

`func NewDowntimeResponseDataWithDefaults() *DowntimeResponseData`

NewDowntimeResponseDataWithDefaults instantiates a new DowntimeResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DowntimeResponseData) GetAttributes() DowntimeResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DowntimeResponseData) GetAttributesOk() (*DowntimeResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DowntimeResponseData) SetAttributes(v DowntimeResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *DowntimeResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *DowntimeResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DowntimeResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DowntimeResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DowntimeResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *DowntimeResponseData) GetRelationships() DowntimeRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *DowntimeResponseData) GetRelationshipsOk() (*DowntimeRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *DowntimeResponseData) SetRelationships(v DowntimeRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *DowntimeResponseData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *DowntimeResponseData) GetType() DowntimeResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DowntimeResponseData) GetTypeOk() (*DowntimeResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DowntimeResponseData) SetType(v DowntimeResourceType)`

SetType sets Type field to given value.

### HasType

`func (o *DowntimeResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


