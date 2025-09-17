# ApplicationSecurityWafExclusionFilterRulesTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | Target a single WAF rule based on its identifier. | [optional] 
**Tags** | Pointer to [**ApplicationSecurityWafExclusionFilterRulesTargetTags**](ApplicationSecurityWafExclusionFilterRulesTargetTags.md) |  | [optional] 

## Methods

### NewApplicationSecurityWafExclusionFilterRulesTarget

`func NewApplicationSecurityWafExclusionFilterRulesTarget() *ApplicationSecurityWafExclusionFilterRulesTarget`

NewApplicationSecurityWafExclusionFilterRulesTarget instantiates a new ApplicationSecurityWafExclusionFilterRulesTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafExclusionFilterRulesTargetWithDefaults

`func NewApplicationSecurityWafExclusionFilterRulesTargetWithDefaults() *ApplicationSecurityWafExclusionFilterRulesTarget`

NewApplicationSecurityWafExclusionFilterRulesTargetWithDefaults instantiates a new ApplicationSecurityWafExclusionFilterRulesTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *ApplicationSecurityWafExclusionFilterRulesTarget) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *ApplicationSecurityWafExclusionFilterRulesTarget) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *ApplicationSecurityWafExclusionFilterRulesTarget) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *ApplicationSecurityWafExclusionFilterRulesTarget) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.

### GetTags

`func (o *ApplicationSecurityWafExclusionFilterRulesTarget) GetTags() ApplicationSecurityWafExclusionFilterRulesTargetTags`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ApplicationSecurityWafExclusionFilterRulesTarget) GetTagsOk() (*ApplicationSecurityWafExclusionFilterRulesTargetTags, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ApplicationSecurityWafExclusionFilterRulesTarget) SetTags(v ApplicationSecurityWafExclusionFilterRulesTargetTags)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ApplicationSecurityWafExclusionFilterRulesTarget) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


