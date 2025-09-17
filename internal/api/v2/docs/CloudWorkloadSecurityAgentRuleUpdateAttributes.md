# CloudWorkloadSecurityAgentRuleUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Actions** | Pointer to [**[]CloudWorkloadSecurityAgentRuleAction**](CloudWorkloadSecurityAgentRuleAction.md) | The array of actions the rule can perform if triggered | [optional] 
**Blocking** | Pointer to **[]string** | The blocking policies that the rule belongs to | [optional] 
**Description** | Pointer to **string** | The description of the Agent rule | [optional] 
**Disabled** | Pointer to **[]string** | The disabled policies that the rule belongs to | [optional] 
**Enabled** | Pointer to **bool** | Whether the Agent rule is enabled | [optional] 
**Expression** | Pointer to **string** | The SECL expression of the Agent rule | [optional] 
**Monitoring** | Pointer to **[]string** | The monitoring policies that the rule belongs to | [optional] 
**PolicyId** | Pointer to **string** | The ID of the policy where the Agent rule is saved | [optional] 
**ProductTags** | Pointer to **[]string** | The list of product tags associated with the rule | [optional] 

## Methods

### NewCloudWorkloadSecurityAgentRuleUpdateAttributes

`func NewCloudWorkloadSecurityAgentRuleUpdateAttributes() *CloudWorkloadSecurityAgentRuleUpdateAttributes`

NewCloudWorkloadSecurityAgentRuleUpdateAttributes instantiates a new CloudWorkloadSecurityAgentRuleUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentRuleUpdateAttributesWithDefaults

`func NewCloudWorkloadSecurityAgentRuleUpdateAttributesWithDefaults() *CloudWorkloadSecurityAgentRuleUpdateAttributes`

NewCloudWorkloadSecurityAgentRuleUpdateAttributesWithDefaults instantiates a new CloudWorkloadSecurityAgentRuleUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActions

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetActions() []CloudWorkloadSecurityAgentRuleAction`

GetActions returns the Actions field if non-nil, zero value otherwise.

### GetActionsOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetActionsOk() (*[]CloudWorkloadSecurityAgentRuleAction, bool)`

GetActionsOk returns a tuple with the Actions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActions

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetActions(v []CloudWorkloadSecurityAgentRuleAction)`

SetActions sets Actions field to given value.

### HasActions

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasActions() bool`

HasActions returns a boolean if a field has been set.

### SetActionsNil

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetActionsNil(b bool)`

 SetActionsNil sets the value for Actions to be an explicit nil

### UnsetActions
`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) UnsetActions()`

UnsetActions ensures that no value is present for Actions, not even an explicit nil
### GetBlocking

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetBlocking() []string`

GetBlocking returns the Blocking field if non-nil, zero value otherwise.

### GetBlockingOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetBlockingOk() (*[]string, bool)`

GetBlockingOk returns a tuple with the Blocking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocking

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetBlocking(v []string)`

SetBlocking sets Blocking field to given value.

### HasBlocking

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasBlocking() bool`

HasBlocking returns a boolean if a field has been set.

### GetDescription

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisabled

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetDisabled() []string`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetDisabledOk() (*[]string, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetDisabled(v []string)`

SetDisabled sets Disabled field to given value.

### HasDisabled

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasDisabled() bool`

HasDisabled returns a boolean if a field has been set.

### GetEnabled

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetExpression

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetExpression(v string)`

SetExpression sets Expression field to given value.

### HasExpression

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasExpression() bool`

HasExpression returns a boolean if a field has been set.

### GetMonitoring

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetMonitoring() []string`

GetMonitoring returns the Monitoring field if non-nil, zero value otherwise.

### GetMonitoringOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetMonitoringOk() (*[]string, bool)`

GetMonitoringOk returns a tuple with the Monitoring field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoring

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetMonitoring(v []string)`

SetMonitoring sets Monitoring field to given value.

### HasMonitoring

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasMonitoring() bool`

HasMonitoring returns a boolean if a field has been set.

### GetPolicyId

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetPolicyId() string`

GetPolicyId returns the PolicyId field if non-nil, zero value otherwise.

### GetPolicyIdOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetPolicyIdOk() (*string, bool)`

GetPolicyIdOk returns a tuple with the PolicyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyId

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetPolicyId(v string)`

SetPolicyId sets PolicyId field to given value.

### HasPolicyId

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasPolicyId() bool`

HasPolicyId returns a boolean if a field has been set.

### GetProductTags

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetProductTags() []string`

GetProductTags returns the ProductTags field if non-nil, zero value otherwise.

### GetProductTagsOk

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) GetProductTagsOk() (*[]string, bool)`

GetProductTagsOk returns a tuple with the ProductTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductTags

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) SetProductTags(v []string)`

SetProductTags sets ProductTags field to given value.

### HasProductTags

`func (o *CloudWorkloadSecurityAgentRuleUpdateAttributes) HasProductTags() bool`

HasProductTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


