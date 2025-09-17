# ApplicationSecurityWafCustomRuleCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | Pointer to [**ApplicationSecurityWafCustomRuleAction**](ApplicationSecurityWafCustomRuleAction.md) |  | [optional] 
**Blocking** | **bool** | Indicates whether the WAF custom rule will block the request. | 
**Conditions** | [**[]ApplicationSecurityWafCustomRuleCondition**](ApplicationSecurityWafCustomRuleCondition.md) | Conditions for which the WAF Custom Rule will triggers, all conditions needs to match in order for the WAF rule to trigger | 
**Enabled** | **bool** | Indicates whether the WAF custom rule is enabled. | 
**Name** | **string** | The Name of the WAF custom rule. | 
**PathGlob** | Pointer to **string** | The path glob for the WAF custom rule. | [optional] 
**Scope** | Pointer to [**[]ApplicationSecurityWafCustomRuleScope**](ApplicationSecurityWafCustomRuleScope.md) | The scope of the WAF custom rule. | [optional] 
**Tags** | [**ApplicationSecurityWafCustomRuleTags**](ApplicationSecurityWafCustomRuleTags.md) |  | 

## Methods

### NewApplicationSecurityWafCustomRuleCreateAttributes

`func NewApplicationSecurityWafCustomRuleCreateAttributes(blocking bool, conditions []ApplicationSecurityWafCustomRuleCondition, enabled bool, name string, tags ApplicationSecurityWafCustomRuleTags, ) *ApplicationSecurityWafCustomRuleCreateAttributes`

NewApplicationSecurityWafCustomRuleCreateAttributes instantiates a new ApplicationSecurityWafCustomRuleCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleCreateAttributesWithDefaults

`func NewApplicationSecurityWafCustomRuleCreateAttributesWithDefaults() *ApplicationSecurityWafCustomRuleCreateAttributes`

NewApplicationSecurityWafCustomRuleCreateAttributesWithDefaults instantiates a new ApplicationSecurityWafCustomRuleCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetAction() ApplicationSecurityWafCustomRuleAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetActionOk() (*ApplicationSecurityWafCustomRuleAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) SetAction(v ApplicationSecurityWafCustomRuleAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetBlocking

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetBlocking() bool`

GetBlocking returns the Blocking field if non-nil, zero value otherwise.

### GetBlockingOk

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetBlockingOk() (*bool, bool)`

GetBlockingOk returns a tuple with the Blocking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocking

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) SetBlocking(v bool)`

SetBlocking sets Blocking field to given value.


### GetConditions

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetConditions() []ApplicationSecurityWafCustomRuleCondition`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetConditionsOk() (*[]ApplicationSecurityWafCustomRuleCondition, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) SetConditions(v []ApplicationSecurityWafCustomRuleCondition)`

SetConditions sets Conditions field to given value.


### GetEnabled

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetName

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetPathGlob

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetPathGlob() string`

GetPathGlob returns the PathGlob field if non-nil, zero value otherwise.

### GetPathGlobOk

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetPathGlobOk() (*string, bool)`

GetPathGlobOk returns a tuple with the PathGlob field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathGlob

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) SetPathGlob(v string)`

SetPathGlob sets PathGlob field to given value.

### HasPathGlob

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) HasPathGlob() bool`

HasPathGlob returns a boolean if a field has been set.

### GetScope

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetScope() []ApplicationSecurityWafCustomRuleScope`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetScopeOk() (*[]ApplicationSecurityWafCustomRuleScope, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) SetScope(v []ApplicationSecurityWafCustomRuleScope)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetTags

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetTags() ApplicationSecurityWafCustomRuleTags`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) GetTagsOk() (*ApplicationSecurityWafCustomRuleTags, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ApplicationSecurityWafCustomRuleCreateAttributes) SetTags(v ApplicationSecurityWafCustomRuleTags)`

SetTags sets Tags field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


