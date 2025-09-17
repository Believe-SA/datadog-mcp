# DeploymentMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | Timestamp of when the app was published. | [optional] 
**UserId** | Pointer to **int64** | The ID of the user who published the app. | [optional] 
**UserName** | Pointer to **string** | The name (or email address) of the user who published the app. | [optional] 
**UserUuid** | Pointer to **string** | The UUID of the user who published the app. | [optional] 

## Methods

### NewDeploymentMetadata

`func NewDeploymentMetadata() *DeploymentMetadata`

NewDeploymentMetadata instantiates a new DeploymentMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeploymentMetadataWithDefaults

`func NewDeploymentMetadataWithDefaults() *DeploymentMetadata`

NewDeploymentMetadataWithDefaults instantiates a new DeploymentMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *DeploymentMetadata) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *DeploymentMetadata) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *DeploymentMetadata) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *DeploymentMetadata) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUserId

`func (o *DeploymentMetadata) GetUserId() int64`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *DeploymentMetadata) GetUserIdOk() (*int64, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *DeploymentMetadata) SetUserId(v int64)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *DeploymentMetadata) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetUserName

`func (o *DeploymentMetadata) GetUserName() string`

GetUserName returns the UserName field if non-nil, zero value otherwise.

### GetUserNameOk

`func (o *DeploymentMetadata) GetUserNameOk() (*string, bool)`

GetUserNameOk returns a tuple with the UserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserName

`func (o *DeploymentMetadata) SetUserName(v string)`

SetUserName sets UserName field to given value.

### HasUserName

`func (o *DeploymentMetadata) HasUserName() bool`

HasUserName returns a boolean if a field has been set.

### GetUserUuid

`func (o *DeploymentMetadata) GetUserUuid() string`

GetUserUuid returns the UserUuid field if non-nil, zero value otherwise.

### GetUserUuidOk

`func (o *DeploymentMetadata) GetUserUuidOk() (*string, bool)`

GetUserUuidOk returns a tuple with the UserUuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserUuid

`func (o *DeploymentMetadata) SetUserUuid(v string)`

SetUserUuid sets UserUuid field to given value.

### HasUserUuid

`func (o *DeploymentMetadata) HasUserUuid() bool`

HasUserUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


