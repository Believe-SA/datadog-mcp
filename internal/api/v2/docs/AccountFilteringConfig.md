# AccountFilteringConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExcludedAccounts** | Pointer to **[]string** | The AWS account IDs to be excluded from your billing dataset. This field is used when &#x60;include_new_accounts&#x60; is &#x60;true&#x60;. | [optional] 
**IncludeNewAccounts** | Pointer to **bool** | Whether or not to automatically include new member accounts by default in your billing dataset. | [optional] 
**IncludedAccounts** | Pointer to **[]string** | The AWS account IDs to be included in your billing dataset. This field is used when &#x60;include_new_accounts&#x60; is &#x60;false&#x60;. | [optional] 

## Methods

### NewAccountFilteringConfig

`func NewAccountFilteringConfig() *AccountFilteringConfig`

NewAccountFilteringConfig instantiates a new AccountFilteringConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountFilteringConfigWithDefaults

`func NewAccountFilteringConfigWithDefaults() *AccountFilteringConfig`

NewAccountFilteringConfigWithDefaults instantiates a new AccountFilteringConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExcludedAccounts

`func (o *AccountFilteringConfig) GetExcludedAccounts() []string`

GetExcludedAccounts returns the ExcludedAccounts field if non-nil, zero value otherwise.

### GetExcludedAccountsOk

`func (o *AccountFilteringConfig) GetExcludedAccountsOk() (*[]string, bool)`

GetExcludedAccountsOk returns a tuple with the ExcludedAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludedAccounts

`func (o *AccountFilteringConfig) SetExcludedAccounts(v []string)`

SetExcludedAccounts sets ExcludedAccounts field to given value.

### HasExcludedAccounts

`func (o *AccountFilteringConfig) HasExcludedAccounts() bool`

HasExcludedAccounts returns a boolean if a field has been set.

### GetIncludeNewAccounts

`func (o *AccountFilteringConfig) GetIncludeNewAccounts() bool`

GetIncludeNewAccounts returns the IncludeNewAccounts field if non-nil, zero value otherwise.

### GetIncludeNewAccountsOk

`func (o *AccountFilteringConfig) GetIncludeNewAccountsOk() (*bool, bool)`

GetIncludeNewAccountsOk returns a tuple with the IncludeNewAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeNewAccounts

`func (o *AccountFilteringConfig) SetIncludeNewAccounts(v bool)`

SetIncludeNewAccounts sets IncludeNewAccounts field to given value.

### HasIncludeNewAccounts

`func (o *AccountFilteringConfig) HasIncludeNewAccounts() bool`

HasIncludeNewAccounts returns a boolean if a field has been set.

### GetIncludedAccounts

`func (o *AccountFilteringConfig) GetIncludedAccounts() []string`

GetIncludedAccounts returns the IncludedAccounts field if non-nil, zero value otherwise.

### GetIncludedAccountsOk

`func (o *AccountFilteringConfig) GetIncludedAccountsOk() (*[]string, bool)`

GetIncludedAccountsOk returns a tuple with the IncludedAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedAccounts

`func (o *AccountFilteringConfig) SetIncludedAccounts(v []string)`

SetIncludedAccounts sets IncludedAccounts field to given value.

### HasIncludedAccounts

`func (o *AccountFilteringConfig) HasIncludedAccounts() bool`

HasIncludedAccounts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


