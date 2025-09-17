# DowntimeResponseIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**DowntimeMonitorIncludedAttributes**](DowntimeMonitorIncludedAttributes.md) |  | [optional] 
**Id** | Pointer to **int64** | ID of the monitor identified by the downtime. | [optional] 
**Relationships** | Pointer to [**UserResponseRelationships**](UserResponseRelationships.md) |  | [optional] 
**Type** | Pointer to [**DowntimeIncludedMonitorType**](DowntimeIncludedMonitorType.md) |  | [optional] [default to MONITORS]

## Methods

### NewDowntimeResponseIncludedItem

`func NewDowntimeResponseIncludedItem() *DowntimeResponseIncludedItem`

NewDowntimeResponseIncludedItem instantiates a new DowntimeResponseIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeResponseIncludedItemWithDefaults

`func NewDowntimeResponseIncludedItemWithDefaults() *DowntimeResponseIncludedItem`

NewDowntimeResponseIncludedItemWithDefaults instantiates a new DowntimeResponseIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DowntimeResponseIncludedItem) GetAttributes() DowntimeMonitorIncludedAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DowntimeResponseIncludedItem) GetAttributesOk() (*DowntimeMonitorIncludedAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DowntimeResponseIncludedItem) SetAttributes(v DowntimeMonitorIncludedAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *DowntimeResponseIncludedItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *DowntimeResponseIncludedItem) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DowntimeResponseIncludedItem) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DowntimeResponseIncludedItem) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *DowntimeResponseIncludedItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *DowntimeResponseIncludedItem) GetRelationships() UserResponseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *DowntimeResponseIncludedItem) GetRelationshipsOk() (*UserResponseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *DowntimeResponseIncludedItem) SetRelationships(v UserResponseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *DowntimeResponseIncludedItem) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *DowntimeResponseIncludedItem) GetType() DowntimeIncludedMonitorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DowntimeResponseIncludedItem) GetTypeOk() (*DowntimeIncludedMonitorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DowntimeResponseIncludedItem) SetType(v DowntimeIncludedMonitorType)`

SetType sets Type field to given value.

### HasType

`func (o *DowntimeResponseIncludedItem) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


