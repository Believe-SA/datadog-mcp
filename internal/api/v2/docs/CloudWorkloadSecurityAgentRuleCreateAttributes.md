# CloudWorkloadSecurityAgentRuleCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Actions** | Pointer to [**[]CloudWorkloadSecurityAgentRuleAction**](CloudWorkloadSecurityAgentRuleAction.md) | The array of actions the rule can perform if triggered | [optional] 
**Blocking** | Pointer to **[]string** | The blocking policies that the rule belongs to | [optional] 
**Description** | Pointer to **string** | The description of the Agent rule. | [optional] 
**Disabled** | Pointer to **[]string** | The disabled policies that the rule belongs to | [optional] 
**Enabled** | Pointer to **bool** | Whether the Agent rule is enabled | [optional] 
**Expression** | **string** | The SECL expression of the Agent rule. | 
**Filters** | Pointer to **[]string** | The platforms the Agent rule is supported on | [optional] 
**Monitoring** | Pointer to **[]string** | The monitoring policies that the rule belongs to | [optional] 
**Name** | **string** | The name of the Agent rule. | 
**PolicyId** | Pointer to **string** | The ID of the policy where the Agent rule is saved | [optional] 
**ProductTags** | Pointer to **[]string** | The list of product tags associated with the rule | [optional] 

## Methods

### NewCloudWorkloadSecurityAgentRuleCreateAttributes

`func NewCloudWorkloadSecurityAgentRuleCreateAttributes(expression string, name string, ) *CloudWorkloadSecurityAgentRuleCreateAttributes`

NewCloudWorkloadSecurityAgentRuleCreateAttributes instantiates a new CloudWorkloadSecurityAgentRuleCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentRuleCreateAttributesWithDefaults

`func NewCloudWorkloadSecurityAgentRuleCreateAttributesWithDefaults() *CloudWorkloadSecurityAgentRuleCreateAttributes`

NewCloudWorkloadSecurityAgentRuleCreateAttributesWithDefaults instantiates a new CloudWorkloadSecurityAgentRuleCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActions

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetActions() []CloudWorkloadSecurityAgentRuleAction`

GetActions returns the Actions field if non-nil, zero value otherwise.

### GetActionsOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetActionsOk() (*[]CloudWorkloadSecurityAgentRuleAction, bool)`

GetActionsOk returns a tuple with the Actions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActions

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetActions(v []CloudWorkloadSecurityAgentRuleAction)`

SetActions sets Actions field to given value.

### HasActions

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasActions() bool`

HasActions returns a boolean if a field has been set.

### SetActionsNil

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetActionsNil(b bool)`

 SetActionsNil sets the value for Actions to be an explicit nil

### UnsetActions
`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) UnsetActions()`

UnsetActions ensures that no value is present for Actions, not even an explicit nil
### GetBlocking

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetBlocking() []string`

GetBlocking returns the Blocking field if non-nil, zero value otherwise.

### GetBlockingOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetBlockingOk() (*[]string, bool)`

GetBlockingOk returns a tuple with the Blocking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocking

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetBlocking(v []string)`

SetBlocking sets Blocking field to given value.

### HasBlocking

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasBlocking() bool`

HasBlocking returns a boolean if a field has been set.

### GetDescription

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisabled

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetDisabled() []string`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetDisabledOk() (*[]string, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetDisabled(v []string)`

SetDisabled sets Disabled field to given value.

### HasDisabled

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasDisabled() bool`

HasDisabled returns a boolean if a field has been set.

### GetEnabled

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetExpression

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetExpression(v string)`

SetExpression sets Expression field to given value.


### GetFilters

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetFilters() []string`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetFiltersOk() (*[]string, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetFilters(v []string)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetMonitoring

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetMonitoring() []string`

GetMonitoring returns the Monitoring field if non-nil, zero value otherwise.

### GetMonitoringOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetMonitoringOk() (*[]string, bool)`

GetMonitoringOk returns a tuple with the Monitoring field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoring

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetMonitoring(v []string)`

SetMonitoring sets Monitoring field to given value.

### HasMonitoring

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasMonitoring() bool`

HasMonitoring returns a boolean if a field has been set.

### GetName

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetPolicyId

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetPolicyId() string`

GetPolicyId returns the PolicyId field if non-nil, zero value otherwise.

### GetPolicyIdOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetPolicyIdOk() (*string, bool)`

GetPolicyIdOk returns a tuple with the PolicyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyId

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetPolicyId(v string)`

SetPolicyId sets PolicyId field to given value.

### HasPolicyId

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasPolicyId() bool`

HasPolicyId returns a boolean if a field has been set.

### GetProductTags

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetProductTags() []string`

GetProductTags returns the ProductTags field if non-nil, zero value otherwise.

### GetProductTagsOk

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) GetProductTagsOk() (*[]string, bool)`

GetProductTagsOk returns a tuple with the ProductTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductTags

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) SetProductTags(v []string)`

SetProductTags sets ProductTags field to given value.

### HasProductTags

`func (o *CloudWorkloadSecurityAgentRuleCreateAttributes) HasProductTags() bool`

HasProductTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


