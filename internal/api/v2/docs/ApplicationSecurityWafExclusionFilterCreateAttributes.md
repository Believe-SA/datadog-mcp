# ApplicationSecurityWafExclusionFilterCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | **string** | A description for the exclusion filter. | 
**Enabled** | **bool** | Indicates whether the exclusion filter is enabled. | 
**IpList** | Pointer to **[]string** | The client IP addresses matched by the exclusion filter (CIDR notation is supported). | [optional] 
**OnMatch** | Pointer to [**ApplicationSecurityWafExclusionFilterOnMatch**](ApplicationSecurityWafExclusionFilterOnMatch.md) |  | [optional] 
**Parameters** | Pointer to **[]string** | A list of parameters matched by the exclusion filter in the HTTP query string and HTTP request body. Nested parameters can be matched by joining fields with a dot character. | [optional] 
**PathGlob** | Pointer to **string** | The HTTP path glob expression matched by the exclusion filter. | [optional] 
**RulesTarget** | Pointer to [**[]ApplicationSecurityWafExclusionFilterRulesTarget**](ApplicationSecurityWafExclusionFilterRulesTarget.md) | The WAF rules targeted by the exclusion filter. | [optional] 
**Scope** | Pointer to [**[]ApplicationSecurityWafExclusionFilterScope**](ApplicationSecurityWafExclusionFilterScope.md) | The services where the exclusion filter is deployed. | [optional] 

## Methods

### NewApplicationSecurityWafExclusionFilterCreateAttributes

`func NewApplicationSecurityWafExclusionFilterCreateAttributes(description string, enabled bool, ) *ApplicationSecurityWafExclusionFilterCreateAttributes`

NewApplicationSecurityWafExclusionFilterCreateAttributes instantiates a new ApplicationSecurityWafExclusionFilterCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafExclusionFilterCreateAttributesWithDefaults

`func NewApplicationSecurityWafExclusionFilterCreateAttributesWithDefaults() *ApplicationSecurityWafExclusionFilterCreateAttributes`

NewApplicationSecurityWafExclusionFilterCreateAttributesWithDefaults instantiates a new ApplicationSecurityWafExclusionFilterCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetEnabled

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetIpList

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetIpList() []string`

GetIpList returns the IpList field if non-nil, zero value otherwise.

### GetIpListOk

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetIpListOk() (*[]string, bool)`

GetIpListOk returns a tuple with the IpList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpList

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) SetIpList(v []string)`

SetIpList sets IpList field to given value.

### HasIpList

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) HasIpList() bool`

HasIpList returns a boolean if a field has been set.

### GetOnMatch

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetOnMatch() ApplicationSecurityWafExclusionFilterOnMatch`

GetOnMatch returns the OnMatch field if non-nil, zero value otherwise.

### GetOnMatchOk

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetOnMatchOk() (*ApplicationSecurityWafExclusionFilterOnMatch, bool)`

GetOnMatchOk returns a tuple with the OnMatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnMatch

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) SetOnMatch(v ApplicationSecurityWafExclusionFilterOnMatch)`

SetOnMatch sets OnMatch field to given value.

### HasOnMatch

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) HasOnMatch() bool`

HasOnMatch returns a boolean if a field has been set.

### GetParameters

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetParameters() []string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetParametersOk() (*[]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) SetParameters(v []string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### GetPathGlob

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetPathGlob() string`

GetPathGlob returns the PathGlob field if non-nil, zero value otherwise.

### GetPathGlobOk

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetPathGlobOk() (*string, bool)`

GetPathGlobOk returns a tuple with the PathGlob field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathGlob

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) SetPathGlob(v string)`

SetPathGlob sets PathGlob field to given value.

### HasPathGlob

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) HasPathGlob() bool`

HasPathGlob returns a boolean if a field has been set.

### GetRulesTarget

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetRulesTarget() []ApplicationSecurityWafExclusionFilterRulesTarget`

GetRulesTarget returns the RulesTarget field if non-nil, zero value otherwise.

### GetRulesTargetOk

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetRulesTargetOk() (*[]ApplicationSecurityWafExclusionFilterRulesTarget, bool)`

GetRulesTargetOk returns a tuple with the RulesTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRulesTarget

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) SetRulesTarget(v []ApplicationSecurityWafExclusionFilterRulesTarget)`

SetRulesTarget sets RulesTarget field to given value.

### HasRulesTarget

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) HasRulesTarget() bool`

HasRulesTarget returns a boolean if a field has been set.

### GetScope

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetScope() []ApplicationSecurityWafExclusionFilterScope`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) GetScopeOk() (*[]ApplicationSecurityWafExclusionFilterScope, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) SetScope(v []ApplicationSecurityWafExclusionFilterScope)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ApplicationSecurityWafExclusionFilterCreateAttributes) HasScope() bool`

HasScope returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


