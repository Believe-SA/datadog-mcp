# AWSAssumeRole

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | **string** | AWS account the connection is created for | 
**ExternalId** | Pointer to **string** | External ID used to scope which connection can be used to assume the role | [optional] [readonly] 
**PrincipalId** | Pointer to **string** | AWS account that will assume the role | [optional] [readonly] 
**Role** | **string** | Role to assume | 
**Type** | [**AWSAssumeRoleType**](AWSAssumeRoleType.md) |  | 

## Methods

### NewAWSAssumeRole

`func NewAWSAssumeRole(accountId string, role string, type_ AWSAssumeRoleType, ) *AWSAssumeRole`

NewAWSAssumeRole instantiates a new AWSAssumeRole object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAssumeRoleWithDefaults

`func NewAWSAssumeRoleWithDefaults() *AWSAssumeRole`

NewAWSAssumeRoleWithDefaults instantiates a new AWSAssumeRole object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *AWSAssumeRole) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *AWSAssumeRole) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *AWSAssumeRole) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.


### GetExternalId

`func (o *AWSAssumeRole) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *AWSAssumeRole) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *AWSAssumeRole) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *AWSAssumeRole) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetPrincipalId

`func (o *AWSAssumeRole) GetPrincipalId() string`

GetPrincipalId returns the PrincipalId field if non-nil, zero value otherwise.

### GetPrincipalIdOk

`func (o *AWSAssumeRole) GetPrincipalIdOk() (*string, bool)`

GetPrincipalIdOk returns a tuple with the PrincipalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrincipalId

`func (o *AWSAssumeRole) SetPrincipalId(v string)`

SetPrincipalId sets PrincipalId field to given value.

### HasPrincipalId

`func (o *AWSAssumeRole) HasPrincipalId() bool`

HasPrincipalId returns a boolean if a field has been set.

### GetRole

`func (o *AWSAssumeRole) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *AWSAssumeRole) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *AWSAssumeRole) SetRole(v string)`

SetRole sets Role field to given value.


### GetType

`func (o *AWSAssumeRole) GetType() AWSAssumeRoleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSAssumeRole) GetTypeOk() (*AWSAssumeRoleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSAssumeRole) SetType(v AWSAssumeRoleType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


