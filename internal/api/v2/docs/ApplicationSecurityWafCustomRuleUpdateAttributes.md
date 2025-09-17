# ApplicationSecurityWafCustomRuleUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | Pointer to [**ApplicationSecurityWafCustomRuleAction**](ApplicationSecurityWafCustomRuleAction.md) |  | [optional] 
**Blocking** | **bool** | Indicates whether the WAF custom rule will block the request. | 
**Conditions** | [**[]ApplicationSecurityWafCustomRuleCondition**](ApplicationSecurityWafCustomRuleCondition.md) | Conditions for which the WAF Custom Rule will triggers, all conditions needs to match in order for the WAF rule to trigger. | 
**Enabled** | **bool** | Indicates whether the WAF custom rule is enabled. | 
**Name** | **string** | The Name of the WAF custom rule. | 
**PathGlob** | Pointer to **string** | The path glob for the WAF custom rule. | [optional] 
**Scope** | Pointer to [**[]ApplicationSecurityWafCustomRuleScope**](ApplicationSecurityWafCustomRuleScope.md) | The scope of the WAF custom rule. | [optional] 
**Tags** | [**ApplicationSecurityWafCustomRuleTags**](ApplicationSecurityWafCustomRuleTags.md) |  | 

## Methods

### NewApplicationSecurityWafCustomRuleUpdateAttributes

`func NewApplicationSecurityWafCustomRuleUpdateAttributes(blocking bool, conditions []ApplicationSecurityWafCustomRuleCondition, enabled bool, name string, tags ApplicationSecurityWafCustomRuleTags, ) *ApplicationSecurityWafCustomRuleUpdateAttributes`

NewApplicationSecurityWafCustomRuleUpdateAttributes instantiates a new ApplicationSecurityWafCustomRuleUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleUpdateAttributesWithDefaults

`func NewApplicationSecurityWafCustomRuleUpdateAttributesWithDefaults() *ApplicationSecurityWafCustomRuleUpdateAttributes`

NewApplicationSecurityWafCustomRuleUpdateAttributesWithDefaults instantiates a new ApplicationSecurityWafCustomRuleUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetAction() ApplicationSecurityWafCustomRuleAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetActionOk() (*ApplicationSecurityWafCustomRuleAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) SetAction(v ApplicationSecurityWafCustomRuleAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetBlocking

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetBlocking() bool`

GetBlocking returns the Blocking field if non-nil, zero value otherwise.

### GetBlockingOk

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetBlockingOk() (*bool, bool)`

GetBlockingOk returns a tuple with the Blocking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocking

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) SetBlocking(v bool)`

SetBlocking sets Blocking field to given value.


### GetConditions

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetConditions() []ApplicationSecurityWafCustomRuleCondition`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetConditionsOk() (*[]ApplicationSecurityWafCustomRuleCondition, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) SetConditions(v []ApplicationSecurityWafCustomRuleCondition)`

SetConditions sets Conditions field to given value.


### GetEnabled

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetName

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetPathGlob

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetPathGlob() string`

GetPathGlob returns the PathGlob field if non-nil, zero value otherwise.

### GetPathGlobOk

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetPathGlobOk() (*string, bool)`

GetPathGlobOk returns a tuple with the PathGlob field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathGlob

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) SetPathGlob(v string)`

SetPathGlob sets PathGlob field to given value.

### HasPathGlob

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) HasPathGlob() bool`

HasPathGlob returns a boolean if a field has been set.

### GetScope

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetScope() []ApplicationSecurityWafCustomRuleScope`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetScopeOk() (*[]ApplicationSecurityWafCustomRuleScope, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) SetScope(v []ApplicationSecurityWafCustomRuleScope)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetTags

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetTags() ApplicationSecurityWafCustomRuleTags`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) GetTagsOk() (*ApplicationSecurityWafCustomRuleTags, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ApplicationSecurityWafCustomRuleUpdateAttributes) SetTags(v ApplicationSecurityWafCustomRuleTags)`

SetTags sets Tags field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


