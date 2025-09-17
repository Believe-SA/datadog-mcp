# AWSAuthConfigRole

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExternalId** | Pointer to **string** | AWS IAM External ID for associated role. | [optional] 
**RoleName** | **string** | AWS IAM Role name. | 

## Methods

### NewAWSAuthConfigRole

`func NewAWSAuthConfigRole(roleName string, ) *AWSAuthConfigRole`

NewAWSAuthConfigRole instantiates a new AWSAuthConfigRole object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAuthConfigRoleWithDefaults

`func NewAWSAuthConfigRoleWithDefaults() *AWSAuthConfigRole`

NewAWSAuthConfigRoleWithDefaults instantiates a new AWSAuthConfigRole object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExternalId

`func (o *AWSAuthConfigRole) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *AWSAuthConfigRole) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *AWSAuthConfigRole) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *AWSAuthConfigRole) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetRoleName

`func (o *AWSAuthConfigRole) GetRoleName() string`

GetRoleName returns the RoleName field if non-nil, zero value otherwise.

### GetRoleNameOk

`func (o *AWSAuthConfigRole) GetRoleNameOk() (*string, bool)`

GetRoleNameOk returns a tuple with the RoleName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleName

`func (o *AWSAuthConfigRole) SetRoleName(v string)`

SetRoleName sets RoleName field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


