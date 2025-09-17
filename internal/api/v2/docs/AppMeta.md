# AppMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | Timestamp of when the app was created. | [optional] 
**DeletedAt** | Pointer to **time.Time** | Timestamp of when the app was deleted. | [optional] 
**OrgId** | Pointer to **int64** | The Datadog organization ID that owns the app. | [optional] 
**UpdatedAt** | Pointer to **time.Time** | Timestamp of when the app was last updated. | [optional] 
**UpdatedSinceDeployment** | Pointer to **bool** | Whether the app was updated since it was last published. Published apps are pinned to a specific version and do not automatically update when the app is updated. | [optional] 
**UserId** | Pointer to **int64** | The ID of the user who created the app. | [optional] 
**UserName** | Pointer to **string** | The name (or email address) of the user who created the app. | [optional] 
**UserUuid** | Pointer to **string** | The UUID of the user who created the app. | [optional] 
**Version** | Pointer to **int64** | The version number of the app. This starts at 1 and increments with each update. | [optional] 

## Methods

### NewAppMeta

`func NewAppMeta() *AppMeta`

NewAppMeta instantiates a new AppMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppMetaWithDefaults

`func NewAppMetaWithDefaults() *AppMeta`

NewAppMetaWithDefaults instantiates a new AppMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *AppMeta) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *AppMeta) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *AppMeta) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *AppMeta) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDeletedAt

`func (o *AppMeta) GetDeletedAt() time.Time`

GetDeletedAt returns the DeletedAt field if non-nil, zero value otherwise.

### GetDeletedAtOk

`func (o *AppMeta) GetDeletedAtOk() (*time.Time, bool)`

GetDeletedAtOk returns a tuple with the DeletedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeletedAt

`func (o *AppMeta) SetDeletedAt(v time.Time)`

SetDeletedAt sets DeletedAt field to given value.

### HasDeletedAt

`func (o *AppMeta) HasDeletedAt() bool`

HasDeletedAt returns a boolean if a field has been set.

### GetOrgId

`func (o *AppMeta) GetOrgId() int64`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *AppMeta) GetOrgIdOk() (*int64, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *AppMeta) SetOrgId(v int64)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *AppMeta) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *AppMeta) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *AppMeta) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *AppMeta) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *AppMeta) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedSinceDeployment

`func (o *AppMeta) GetUpdatedSinceDeployment() bool`

GetUpdatedSinceDeployment returns the UpdatedSinceDeployment field if non-nil, zero value otherwise.

### GetUpdatedSinceDeploymentOk

`func (o *AppMeta) GetUpdatedSinceDeploymentOk() (*bool, bool)`

GetUpdatedSinceDeploymentOk returns a tuple with the UpdatedSinceDeployment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedSinceDeployment

`func (o *AppMeta) SetUpdatedSinceDeployment(v bool)`

SetUpdatedSinceDeployment sets UpdatedSinceDeployment field to given value.

### HasUpdatedSinceDeployment

`func (o *AppMeta) HasUpdatedSinceDeployment() bool`

HasUpdatedSinceDeployment returns a boolean if a field has been set.

### GetUserId

`func (o *AppMeta) GetUserId() int64`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *AppMeta) GetUserIdOk() (*int64, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *AppMeta) SetUserId(v int64)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *AppMeta) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetUserName

`func (o *AppMeta) GetUserName() string`

GetUserName returns the UserName field if non-nil, zero value otherwise.

### GetUserNameOk

`func (o *AppMeta) GetUserNameOk() (*string, bool)`

GetUserNameOk returns a tuple with the UserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserName

`func (o *AppMeta) SetUserName(v string)`

SetUserName sets UserName field to given value.

### HasUserName

`func (o *AppMeta) HasUserName() bool`

HasUserName returns a boolean if a field has been set.

### GetUserUuid

`func (o *AppMeta) GetUserUuid() string`

GetUserUuid returns the UserUuid field if non-nil, zero value otherwise.

### GetUserUuidOk

`func (o *AppMeta) GetUserUuidOk() (*string, bool)`

GetUserUuidOk returns a tuple with the UserUuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserUuid

`func (o *AppMeta) SetUserUuid(v string)`

SetUserUuid sets UserUuid field to given value.

### HasUserUuid

`func (o *AppMeta) HasUserUuid() bool`

HasUserUuid returns a boolean if a field has been set.

### GetVersion

`func (o *AppMeta) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *AppMeta) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *AppMeta) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *AppMeta) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


