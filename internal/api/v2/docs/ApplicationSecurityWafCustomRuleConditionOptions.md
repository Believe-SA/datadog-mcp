# ApplicationSecurityWafCustomRuleConditionOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CaseSensitive** | Pointer to **bool** | Evaluate the value as case sensitive. | [optional] [default to false]
**MinLength** | Pointer to **int64** | Only evaluate this condition if the value has a minimum amount of characters. | [optional] [default to 0]

## Methods

### NewApplicationSecurityWafCustomRuleConditionOptions

`func NewApplicationSecurityWafCustomRuleConditionOptions() *ApplicationSecurityWafCustomRuleConditionOptions`

NewApplicationSecurityWafCustomRuleConditionOptions instantiates a new ApplicationSecurityWafCustomRuleConditionOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleConditionOptionsWithDefaults

`func NewApplicationSecurityWafCustomRuleConditionOptionsWithDefaults() *ApplicationSecurityWafCustomRuleConditionOptions`

NewApplicationSecurityWafCustomRuleConditionOptionsWithDefaults instantiates a new ApplicationSecurityWafCustomRuleConditionOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCaseSensitive

`func (o *ApplicationSecurityWafCustomRuleConditionOptions) GetCaseSensitive() bool`

GetCaseSensitive returns the CaseSensitive field if non-nil, zero value otherwise.

### GetCaseSensitiveOk

`func (o *ApplicationSecurityWafCustomRuleConditionOptions) GetCaseSensitiveOk() (*bool, bool)`

GetCaseSensitiveOk returns a tuple with the CaseSensitive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaseSensitive

`func (o *ApplicationSecurityWafCustomRuleConditionOptions) SetCaseSensitive(v bool)`

SetCaseSensitive sets CaseSensitive field to given value.

### HasCaseSensitive

`func (o *ApplicationSecurityWafCustomRuleConditionOptions) HasCaseSensitive() bool`

HasCaseSensitive returns a boolean if a field has been set.

### GetMinLength

`func (o *ApplicationSecurityWafCustomRuleConditionOptions) GetMinLength() int64`

GetMinLength returns the MinLength field if non-nil, zero value otherwise.

### GetMinLengthOk

`func (o *ApplicationSecurityWafCustomRuleConditionOptions) GetMinLengthOk() (*int64, bool)`

GetMinLengthOk returns a tuple with the MinLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinLength

`func (o *ApplicationSecurityWafCustomRuleConditionOptions) SetMinLength(v int64)`

SetMinLength sets MinLength field to given value.

### HasMinLength

`func (o *ApplicationSecurityWafCustomRuleConditionOptions) HasMinLength() bool`

HasMinLength returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


