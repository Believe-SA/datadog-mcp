# CloudWorkloadSecurityAgentRuleAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Actions** | Pointer to [**[]CloudWorkloadSecurityAgentRuleAction**](CloudWorkloadSecurityAgentRuleAction.md) | The array of actions the rule can perform if triggered | [optional] 
**AgentConstraint** | Pointer to **string** | The version of the Agent | [optional] 
**Blocking** | Pointer to **[]string** | The blocking policies that the rule belongs to | [optional] 
**Category** | Pointer to **string** | The category of the Agent rule | [optional] 
**CreationAuthorUuId** | Pointer to **string** | The ID of the user who created the rule | [optional] 
**CreationDate** | Pointer to **int64** | When the Agent rule was created, timestamp in milliseconds | [optional] 
**Creator** | Pointer to [**CloudWorkloadSecurityAgentRuleCreatorAttributes**](CloudWorkloadSecurityAgentRuleCreatorAttributes.md) |  | [optional] 
**DefaultRule** | Pointer to **bool** | Whether the rule is included by default | [optional] 
**Description** | Pointer to **string** | The description of the Agent rule | [optional] 
**Disabled** | Pointer to **[]string** | The disabled policies that the rule belongs to | [optional] 
**Enabled** | Pointer to **bool** | Whether the Agent rule is enabled | [optional] 
**Expression** | Pointer to **string** | The SECL expression of the Agent rule | [optional] 
**Filters** | Pointer to **[]string** | The platforms the Agent rule is supported on | [optional] 
**Monitoring** | Pointer to **[]string** | The monitoring policies that the rule belongs to | [optional] 
**Name** | Pointer to **string** | The name of the Agent rule | [optional] 
**ProductTags** | Pointer to **[]string** | The list of product tags associated with the rule | [optional] 
**UpdateAuthorUuId** | Pointer to **string** | The ID of the user who updated the rule | [optional] 
**UpdateDate** | Pointer to **int64** | Timestamp in milliseconds when the Agent rule was last updated | [optional] 
**UpdatedAt** | Pointer to **int64** | When the Agent rule was last updated, timestamp in milliseconds | [optional] 
**Updater** | Pointer to [**CloudWorkloadSecurityAgentRuleUpdaterAttributes**](CloudWorkloadSecurityAgentRuleUpdaterAttributes.md) |  | [optional] 
**Version** | Pointer to **int64** | The version of the Agent rule | [optional] 

## Methods

### NewCloudWorkloadSecurityAgentRuleAttributes

`func NewCloudWorkloadSecurityAgentRuleAttributes() *CloudWorkloadSecurityAgentRuleAttributes`

NewCloudWorkloadSecurityAgentRuleAttributes instantiates a new CloudWorkloadSecurityAgentRuleAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentRuleAttributesWithDefaults

`func NewCloudWorkloadSecurityAgentRuleAttributesWithDefaults() *CloudWorkloadSecurityAgentRuleAttributes`

NewCloudWorkloadSecurityAgentRuleAttributesWithDefaults instantiates a new CloudWorkloadSecurityAgentRuleAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActions

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetActions() []CloudWorkloadSecurityAgentRuleAction`

GetActions returns the Actions field if non-nil, zero value otherwise.

### GetActionsOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetActionsOk() (*[]CloudWorkloadSecurityAgentRuleAction, bool)`

GetActionsOk returns a tuple with the Actions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActions

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetActions(v []CloudWorkloadSecurityAgentRuleAction)`

SetActions sets Actions field to given value.

### HasActions

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasActions() bool`

HasActions returns a boolean if a field has been set.

### SetActionsNil

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetActionsNil(b bool)`

 SetActionsNil sets the value for Actions to be an explicit nil

### UnsetActions
`func (o *CloudWorkloadSecurityAgentRuleAttributes) UnsetActions()`

UnsetActions ensures that no value is present for Actions, not even an explicit nil
### GetAgentConstraint

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetAgentConstraint() string`

GetAgentConstraint returns the AgentConstraint field if non-nil, zero value otherwise.

### GetAgentConstraintOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetAgentConstraintOk() (*string, bool)`

GetAgentConstraintOk returns a tuple with the AgentConstraint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentConstraint

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetAgentConstraint(v string)`

SetAgentConstraint sets AgentConstraint field to given value.

### HasAgentConstraint

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasAgentConstraint() bool`

HasAgentConstraint returns a boolean if a field has been set.

### GetBlocking

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetBlocking() []string`

GetBlocking returns the Blocking field if non-nil, zero value otherwise.

### GetBlockingOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetBlockingOk() (*[]string, bool)`

GetBlockingOk returns a tuple with the Blocking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocking

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetBlocking(v []string)`

SetBlocking sets Blocking field to given value.

### HasBlocking

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasBlocking() bool`

HasBlocking returns a boolean if a field has been set.

### GetCategory

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetCreationAuthorUuId

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetCreationAuthorUuId() string`

GetCreationAuthorUuId returns the CreationAuthorUuId field if non-nil, zero value otherwise.

### GetCreationAuthorUuIdOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetCreationAuthorUuIdOk() (*string, bool)`

GetCreationAuthorUuIdOk returns a tuple with the CreationAuthorUuId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationAuthorUuId

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetCreationAuthorUuId(v string)`

SetCreationAuthorUuId sets CreationAuthorUuId field to given value.

### HasCreationAuthorUuId

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasCreationAuthorUuId() bool`

HasCreationAuthorUuId returns a boolean if a field has been set.

### GetCreationDate

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetCreationDate() int64`

GetCreationDate returns the CreationDate field if non-nil, zero value otherwise.

### GetCreationDateOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetCreationDateOk() (*int64, bool)`

GetCreationDateOk returns a tuple with the CreationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationDate

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetCreationDate(v int64)`

SetCreationDate sets CreationDate field to given value.

### HasCreationDate

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasCreationDate() bool`

HasCreationDate returns a boolean if a field has been set.

### GetCreator

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetCreator() CloudWorkloadSecurityAgentRuleCreatorAttributes`

GetCreator returns the Creator field if non-nil, zero value otherwise.

### GetCreatorOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetCreatorOk() (*CloudWorkloadSecurityAgentRuleCreatorAttributes, bool)`

GetCreatorOk returns a tuple with the Creator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreator

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetCreator(v CloudWorkloadSecurityAgentRuleCreatorAttributes)`

SetCreator sets Creator field to given value.

### HasCreator

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasCreator() bool`

HasCreator returns a boolean if a field has been set.

### GetDefaultRule

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetDefaultRule() bool`

GetDefaultRule returns the DefaultRule field if non-nil, zero value otherwise.

### GetDefaultRuleOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetDefaultRuleOk() (*bool, bool)`

GetDefaultRuleOk returns a tuple with the DefaultRule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultRule

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetDefaultRule(v bool)`

SetDefaultRule sets DefaultRule field to given value.

### HasDefaultRule

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasDefaultRule() bool`

HasDefaultRule returns a boolean if a field has been set.

### GetDescription

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisabled

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetDisabled() []string`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetDisabledOk() (*[]string, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetDisabled(v []string)`

SetDisabled sets Disabled field to given value.

### HasDisabled

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasDisabled() bool`

HasDisabled returns a boolean if a field has been set.

### GetEnabled

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetExpression

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetExpression(v string)`

SetExpression sets Expression field to given value.

### HasExpression

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasExpression() bool`

HasExpression returns a boolean if a field has been set.

### GetFilters

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetFilters() []string`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetFiltersOk() (*[]string, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetFilters(v []string)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetMonitoring

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetMonitoring() []string`

GetMonitoring returns the Monitoring field if non-nil, zero value otherwise.

### GetMonitoringOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetMonitoringOk() (*[]string, bool)`

GetMonitoringOk returns a tuple with the Monitoring field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoring

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetMonitoring(v []string)`

SetMonitoring sets Monitoring field to given value.

### HasMonitoring

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasMonitoring() bool`

HasMonitoring returns a boolean if a field has been set.

### GetName

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetProductTags

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetProductTags() []string`

GetProductTags returns the ProductTags field if non-nil, zero value otherwise.

### GetProductTagsOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetProductTagsOk() (*[]string, bool)`

GetProductTagsOk returns a tuple with the ProductTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductTags

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetProductTags(v []string)`

SetProductTags sets ProductTags field to given value.

### HasProductTags

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasProductTags() bool`

HasProductTags returns a boolean if a field has been set.

### GetUpdateAuthorUuId

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetUpdateAuthorUuId() string`

GetUpdateAuthorUuId returns the UpdateAuthorUuId field if non-nil, zero value otherwise.

### GetUpdateAuthorUuIdOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetUpdateAuthorUuIdOk() (*string, bool)`

GetUpdateAuthorUuIdOk returns a tuple with the UpdateAuthorUuId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateAuthorUuId

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetUpdateAuthorUuId(v string)`

SetUpdateAuthorUuId sets UpdateAuthorUuId field to given value.

### HasUpdateAuthorUuId

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasUpdateAuthorUuId() bool`

HasUpdateAuthorUuId returns a boolean if a field has been set.

### GetUpdateDate

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetUpdateDate() int64`

GetUpdateDate returns the UpdateDate field if non-nil, zero value otherwise.

### GetUpdateDateOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetUpdateDateOk() (*int64, bool)`

GetUpdateDateOk returns a tuple with the UpdateDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateDate

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetUpdateDate(v int64)`

SetUpdateDate sets UpdateDate field to given value.

### HasUpdateDate

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasUpdateDate() bool`

HasUpdateDate returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdater

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetUpdater() CloudWorkloadSecurityAgentRuleUpdaterAttributes`

GetUpdater returns the Updater field if non-nil, zero value otherwise.

### GetUpdaterOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetUpdaterOk() (*CloudWorkloadSecurityAgentRuleUpdaterAttributes, bool)`

GetUpdaterOk returns a tuple with the Updater field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdater

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetUpdater(v CloudWorkloadSecurityAgentRuleUpdaterAttributes)`

SetUpdater sets Updater field to given value.

### HasUpdater

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasUpdater() bool`

HasUpdater returns a boolean if a field has been set.

### GetVersion

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *CloudWorkloadSecurityAgentRuleAttributes) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *CloudWorkloadSecurityAgentRuleAttributes) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *CloudWorkloadSecurityAgentRuleAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


