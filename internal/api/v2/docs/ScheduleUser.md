# ScheduleUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ScheduleUserAttributes**](ScheduleUserAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique user identifier. | [optional] 
**Type** | [**ScheduleUserType**](ScheduleUserType.md) |  | [default to USERS]

## Methods

### NewScheduleUser

`func NewScheduleUser(type_ ScheduleUserType, ) *ScheduleUser`

NewScheduleUser instantiates a new ScheduleUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleUserWithDefaults

`func NewScheduleUserWithDefaults() *ScheduleUser`

NewScheduleUserWithDefaults instantiates a new ScheduleUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ScheduleUser) GetAttributes() ScheduleUserAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ScheduleUser) GetAttributesOk() (*ScheduleUserAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ScheduleUser) SetAttributes(v ScheduleUserAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ScheduleUser) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ScheduleUser) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduleUser) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduleUser) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduleUser) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ScheduleUser) GetType() ScheduleUserType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScheduleUser) GetTypeOk() (*ScheduleUserType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScheduleUser) SetType(v ScheduleUserType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


