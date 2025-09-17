# ScheduleDataIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ScheduleUserAttributes**](ScheduleUserAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique user identifier. | [optional] 
**Type** | [**ScheduleUserType**](ScheduleUserType.md) |  | [default to USERS]
**Relationships** | Pointer to [**ScheduleMemberRelationships**](ScheduleMemberRelationships.md) |  | [optional] 

## Methods

### NewScheduleDataIncludedItem

`func NewScheduleDataIncludedItem(type_ ScheduleUserType, ) *ScheduleDataIncludedItem`

NewScheduleDataIncludedItem instantiates a new ScheduleDataIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleDataIncludedItemWithDefaults

`func NewScheduleDataIncludedItemWithDefaults() *ScheduleDataIncludedItem`

NewScheduleDataIncludedItemWithDefaults instantiates a new ScheduleDataIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ScheduleDataIncludedItem) GetAttributes() ScheduleUserAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ScheduleDataIncludedItem) GetAttributesOk() (*ScheduleUserAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ScheduleDataIncludedItem) SetAttributes(v ScheduleUserAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ScheduleDataIncludedItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ScheduleDataIncludedItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduleDataIncludedItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduleDataIncludedItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduleDataIncludedItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ScheduleDataIncludedItem) GetType() ScheduleUserType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScheduleDataIncludedItem) GetTypeOk() (*ScheduleUserType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScheduleDataIncludedItem) SetType(v ScheduleUserType)`

SetType sets Type field to given value.


### GetRelationships

`func (o *ScheduleDataIncludedItem) GetRelationships() ScheduleMemberRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ScheduleDataIncludedItem) GetRelationshipsOk() (*ScheduleMemberRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ScheduleDataIncludedItem) SetRelationships(v ScheduleMemberRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ScheduleDataIncludedItem) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


