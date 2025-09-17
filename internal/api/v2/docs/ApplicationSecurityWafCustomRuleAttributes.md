# ApplicationSecurityWafCustomRuleAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | Pointer to [**ApplicationSecurityWafCustomRuleAction**](ApplicationSecurityWafCustomRuleAction.md) |  | [optional] 
**Blocking** | **bool** | Indicates whether the WAF custom rule will block the request. | 
**Conditions** | [**[]ApplicationSecurityWafCustomRuleCondition**](ApplicationSecurityWafCustomRuleCondition.md) | Conditions for which the WAF Custom Rule will triggers, all conditions needs to match in order for the WAF rule to trigger. | 
**Enabled** | **bool** | Indicates whether the WAF custom rule is enabled. | 
**Metadata** | Pointer to [**ApplicationSecurityWafCustomRuleMetadata**](ApplicationSecurityWafCustomRuleMetadata.md) |  | [optional] 
**Name** | **string** | The Name of the WAF custom rule. | 
**PathGlob** | Pointer to **string** | The path glob for the WAF custom rule. | [optional] 
**Scope** | Pointer to [**[]ApplicationSecurityWafCustomRuleScope**](ApplicationSecurityWafCustomRuleScope.md) | The scope of the WAF custom rule. | [optional] 
**Tags** | [**ApplicationSecurityWafCustomRuleTags**](ApplicationSecurityWafCustomRuleTags.md) |  | 

## Methods

### NewApplicationSecurityWafCustomRuleAttributes

`func NewApplicationSecurityWafCustomRuleAttributes(blocking bool, conditions []ApplicationSecurityWafCustomRuleCondition, enabled bool, name string, tags ApplicationSecurityWafCustomRuleTags, ) *ApplicationSecurityWafCustomRuleAttributes`

NewApplicationSecurityWafCustomRuleAttributes instantiates a new ApplicationSecurityWafCustomRuleAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleAttributesWithDefaults

`func NewApplicationSecurityWafCustomRuleAttributesWithDefaults() *ApplicationSecurityWafCustomRuleAttributes`

NewApplicationSecurityWafCustomRuleAttributesWithDefaults instantiates a new ApplicationSecurityWafCustomRuleAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetAction() ApplicationSecurityWafCustomRuleAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetActionOk() (*ApplicationSecurityWafCustomRuleAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetAction(v ApplicationSecurityWafCustomRuleAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *ApplicationSecurityWafCustomRuleAttributes) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetBlocking

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetBlocking() bool`

GetBlocking returns the Blocking field if non-nil, zero value otherwise.

### GetBlockingOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetBlockingOk() (*bool, bool)`

GetBlockingOk returns a tuple with the Blocking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocking

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetBlocking(v bool)`

SetBlocking sets Blocking field to given value.


### GetConditions

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetConditions() []ApplicationSecurityWafCustomRuleCondition`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetConditionsOk() (*[]ApplicationSecurityWafCustomRuleCondition, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetConditions(v []ApplicationSecurityWafCustomRuleCondition)`

SetConditions sets Conditions field to given value.


### GetEnabled

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetMetadata

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetMetadata() ApplicationSecurityWafCustomRuleMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetMetadataOk() (*ApplicationSecurityWafCustomRuleMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetMetadata(v ApplicationSecurityWafCustomRuleMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ApplicationSecurityWafCustomRuleAttributes) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetName

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetPathGlob

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetPathGlob() string`

GetPathGlob returns the PathGlob field if non-nil, zero value otherwise.

### GetPathGlobOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetPathGlobOk() (*string, bool)`

GetPathGlobOk returns a tuple with the PathGlob field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathGlob

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetPathGlob(v string)`

SetPathGlob sets PathGlob field to given value.

### HasPathGlob

`func (o *ApplicationSecurityWafCustomRuleAttributes) HasPathGlob() bool`

HasPathGlob returns a boolean if a field has been set.

### GetScope

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetScope() []ApplicationSecurityWafCustomRuleScope`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetScopeOk() (*[]ApplicationSecurityWafCustomRuleScope, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetScope(v []ApplicationSecurityWafCustomRuleScope)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ApplicationSecurityWafCustomRuleAttributes) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetTags

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetTags() ApplicationSecurityWafCustomRuleTags`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ApplicationSecurityWafCustomRuleAttributes) GetTagsOk() (*ApplicationSecurityWafCustomRuleTags, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ApplicationSecurityWafCustomRuleAttributes) SetTags(v ApplicationSecurityWafCustomRuleTags)`

SetTags sets Tags field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


