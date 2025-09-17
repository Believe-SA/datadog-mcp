# ApplicationSecurityWafCustomRuleConditionInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | [**ApplicationSecurityWafCustomRuleConditionInputAddress**](ApplicationSecurityWafCustomRuleConditionInputAddress.md) |  | 
**KeyPath** | Pointer to **[]string** | Specific path for the input. | [optional] 

## Methods

### NewApplicationSecurityWafCustomRuleConditionInput

`func NewApplicationSecurityWafCustomRuleConditionInput(address ApplicationSecurityWafCustomRuleConditionInputAddress, ) *ApplicationSecurityWafCustomRuleConditionInput`

NewApplicationSecurityWafCustomRuleConditionInput instantiates a new ApplicationSecurityWafCustomRuleConditionInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleConditionInputWithDefaults

`func NewApplicationSecurityWafCustomRuleConditionInputWithDefaults() *ApplicationSecurityWafCustomRuleConditionInput`

NewApplicationSecurityWafCustomRuleConditionInputWithDefaults instantiates a new ApplicationSecurityWafCustomRuleConditionInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *ApplicationSecurityWafCustomRuleConditionInput) GetAddress() ApplicationSecurityWafCustomRuleConditionInputAddress`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *ApplicationSecurityWafCustomRuleConditionInput) GetAddressOk() (*ApplicationSecurityWafCustomRuleConditionInputAddress, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *ApplicationSecurityWafCustomRuleConditionInput) SetAddress(v ApplicationSecurityWafCustomRuleConditionInputAddress)`

SetAddress sets Address field to given value.


### GetKeyPath

`func (o *ApplicationSecurityWafCustomRuleConditionInput) GetKeyPath() []string`

GetKeyPath returns the KeyPath field if non-nil, zero value otherwise.

### GetKeyPathOk

`func (o *ApplicationSecurityWafCustomRuleConditionInput) GetKeyPathOk() (*[]string, bool)`

GetKeyPathOk returns a tuple with the KeyPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyPath

`func (o *ApplicationSecurityWafCustomRuleConditionInput) SetKeyPath(v []string)`

SetKeyPath sets KeyPath field to given value.

### HasKeyPath

`func (o *ApplicationSecurityWafCustomRuleConditionInput) HasKeyPath() bool`

HasKeyPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


