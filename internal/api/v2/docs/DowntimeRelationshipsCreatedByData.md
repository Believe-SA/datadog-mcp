# DowntimeRelationshipsCreatedByData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | User ID of the downtime creator. | [optional] 
**Type** | Pointer to [**UsersType**](UsersType.md) |  | [optional] [default to USERS]

## Methods

### NewDowntimeRelationshipsCreatedByData

`func NewDowntimeRelationshipsCreatedByData() *DowntimeRelationshipsCreatedByData`

NewDowntimeRelationshipsCreatedByData instantiates a new DowntimeRelationshipsCreatedByData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeRelationshipsCreatedByDataWithDefaults

`func NewDowntimeRelationshipsCreatedByDataWithDefaults() *DowntimeRelationshipsCreatedByData`

NewDowntimeRelationshipsCreatedByDataWithDefaults instantiates a new DowntimeRelationshipsCreatedByData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DowntimeRelationshipsCreatedByData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DowntimeRelationshipsCreatedByData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DowntimeRelationshipsCreatedByData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DowntimeRelationshipsCreatedByData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *DowntimeRelationshipsCreatedByData) GetType() UsersType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DowntimeRelationshipsCreatedByData) GetTypeOk() (*UsersType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DowntimeRelationshipsCreatedByData) SetType(v UsersType)`

SetType sets Type field to given value.

### HasType

`func (o *DowntimeRelationshipsCreatedByData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


