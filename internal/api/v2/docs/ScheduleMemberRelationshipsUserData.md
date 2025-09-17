# ScheduleMemberRelationshipsUserData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The user&#39;s unique identifier. | 
**Type** | [**ScheduleMemberRelationshipsUserDataType**](ScheduleMemberRelationshipsUserDataType.md) |  | [default to USERS]

## Methods

### NewScheduleMemberRelationshipsUserData

`func NewScheduleMemberRelationshipsUserData(id string, type_ ScheduleMemberRelationshipsUserDataType, ) *ScheduleMemberRelationshipsUserData`

NewScheduleMemberRelationshipsUserData instantiates a new ScheduleMemberRelationshipsUserData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleMemberRelationshipsUserDataWithDefaults

`func NewScheduleMemberRelationshipsUserDataWithDefaults() *ScheduleMemberRelationshipsUserData`

NewScheduleMemberRelationshipsUserDataWithDefaults instantiates a new ScheduleMemberRelationshipsUserData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScheduleMemberRelationshipsUserData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduleMemberRelationshipsUserData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduleMemberRelationshipsUserData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ScheduleMemberRelationshipsUserData) GetType() ScheduleMemberRelationshipsUserDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScheduleMemberRelationshipsUserData) GetTypeOk() (*ScheduleMemberRelationshipsUserDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScheduleMemberRelationshipsUserData) SetType(v ScheduleMemberRelationshipsUserDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


