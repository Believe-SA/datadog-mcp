# AWSAssumeRoleUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | Pointer to **string** | AWS account the connection is created for | [optional] 
**GenerateNewExternalId** | Pointer to **bool** | The &#x60;AWSAssumeRoleUpdate&#x60; &#x60;generate_new_external_id&#x60;. | [optional] 
**Role** | Pointer to **string** | Role to assume | [optional] 
**Type** | [**AWSAssumeRoleType**](AWSAssumeRoleType.md) |  | 

## Methods

### NewAWSAssumeRoleUpdate

`func NewAWSAssumeRoleUpdate(type_ AWSAssumeRoleType, ) *AWSAssumeRoleUpdate`

NewAWSAssumeRoleUpdate instantiates a new AWSAssumeRoleUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAssumeRoleUpdateWithDefaults

`func NewAWSAssumeRoleUpdateWithDefaults() *AWSAssumeRoleUpdate`

NewAWSAssumeRoleUpdateWithDefaults instantiates a new AWSAssumeRoleUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *AWSAssumeRoleUpdate) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *AWSAssumeRoleUpdate) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *AWSAssumeRoleUpdate) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *AWSAssumeRoleUpdate) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.

### GetGenerateNewExternalId

`func (o *AWSAssumeRoleUpdate) GetGenerateNewExternalId() bool`

GetGenerateNewExternalId returns the GenerateNewExternalId field if non-nil, zero value otherwise.

### GetGenerateNewExternalIdOk

`func (o *AWSAssumeRoleUpdate) GetGenerateNewExternalIdOk() (*bool, bool)`

GetGenerateNewExternalIdOk returns a tuple with the GenerateNewExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenerateNewExternalId

`func (o *AWSAssumeRoleUpdate) SetGenerateNewExternalId(v bool)`

SetGenerateNewExternalId sets GenerateNewExternalId field to given value.

### HasGenerateNewExternalId

`func (o *AWSAssumeRoleUpdate) HasGenerateNewExternalId() bool`

HasGenerateNewExternalId returns a boolean if a field has been set.

### GetRole

`func (o *AWSAssumeRoleUpdate) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *AWSAssumeRoleUpdate) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *AWSAssumeRoleUpdate) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *AWSAssumeRoleUpdate) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetType

`func (o *AWSAssumeRoleUpdate) GetType() AWSAssumeRoleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSAssumeRoleUpdate) GetTypeOk() (*AWSAssumeRoleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSAssumeRoleUpdate) SetType(v AWSAssumeRoleType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


