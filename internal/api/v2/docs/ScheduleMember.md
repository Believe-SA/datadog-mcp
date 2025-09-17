# ScheduleMember

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique identifier for this schedule member. | [optional] 
**Relationships** | Pointer to [**ScheduleMemberRelationships**](ScheduleMemberRelationships.md) |  | [optional] 
**Type** | [**ScheduleMemberType**](ScheduleMemberType.md) |  | [default to MEMBERS]

## Methods

### NewScheduleMember

`func NewScheduleMember(type_ ScheduleMemberType, ) *ScheduleMember`

NewScheduleMember instantiates a new ScheduleMember object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleMemberWithDefaults

`func NewScheduleMemberWithDefaults() *ScheduleMember`

NewScheduleMemberWithDefaults instantiates a new ScheduleMember object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScheduleMember) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduleMember) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduleMember) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduleMember) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *ScheduleMember) GetRelationships() ScheduleMemberRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ScheduleMember) GetRelationshipsOk() (*ScheduleMemberRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ScheduleMember) SetRelationships(v ScheduleMemberRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ScheduleMember) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *ScheduleMember) GetType() ScheduleMemberType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScheduleMember) GetTypeOk() (*ScheduleMemberType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScheduleMember) SetType(v ScheduleMemberType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


