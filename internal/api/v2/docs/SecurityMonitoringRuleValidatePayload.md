# SecurityMonitoringRuleValidatePayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CalculatedFields** | Pointer to [**[]CalculatedField**](CalculatedField.md) | Calculated fields. Only allowed for scheduled rules - in other words, when schedulingOptions is also defined. | [optional] 
**Cases** | [**[]CloudConfigurationRuleCaseCreate**](CloudConfigurationRuleCaseCreate.md) | Description of generated findings and signals (severity and channels to be notified in case of a signal). Must contain exactly one item.  | 
**CustomMessage** | Pointer to **string** | Custom/Overridden message for generated signals (used in case of Default rule update). | [optional] 
**CustomName** | Pointer to **string** | Custom/Overridden name of the rule (used in case of Default rule update). | [optional] 
**Filters** | Pointer to [**[]SecurityMonitoringFilter**](SecurityMonitoringFilter.md) | Additional queries to filter matched events before they are processed. | [optional] 
**GroupSignalsBy** | Pointer to **[]string** | Additional grouping to perform on top of the existing groups in the query section. Must be a subset of the existing groups. | [optional] 
**HasExtendedTitle** | Pointer to **bool** | Whether the notifications include the triggering group-by values in their title. | [optional] 
**IsEnabled** | **bool** | Whether the rule is enabled. | 
**Message** | **string** | Message in markdown format for generated findings and signals. | 
**Name** | **string** | The name of the rule. | 
**Options** | [**CloudConfigurationRuleOptions**](CloudConfigurationRuleOptions.md) |  | 
**Queries** | [**[]SecurityMonitoringSignalRuleQuery**](SecurityMonitoringSignalRuleQuery.md) | Queries for selecting signals which are part of the rule. | 
**ReferenceTables** | Pointer to [**[]SecurityMonitoringReferenceTable**](SecurityMonitoringReferenceTable.md) | Reference tables for the rule. | [optional] 
**SchedulingOptions** | Pointer to [**NullableSecurityMonitoringSchedulingOptions**](SecurityMonitoringSchedulingOptions.md) |  | [optional] 
**Tags** | Pointer to **[]string** | Tags for generated findings and signals. | [optional] 
**ThirdPartyCases** | Pointer to [**[]SecurityMonitoringThirdPartyRuleCaseCreate**](SecurityMonitoringThirdPartyRuleCaseCreate.md) | Cases for generating signals from third-party rules. Only available for third-party rules. | [optional] 
**Type** | Pointer to [**CloudConfigurationRuleType**](CloudConfigurationRuleType.md) |  | [optional] 
**ComplianceSignalOptions** | [**CloudConfigurationRuleComplianceSignalOptions**](CloudConfigurationRuleComplianceSignalOptions.md) |  | 

## Methods

### NewSecurityMonitoringRuleValidatePayload

`func NewSecurityMonitoringRuleValidatePayload(cases []CloudConfigurationRuleCaseCreate, isEnabled bool, message string, name string, options CloudConfigurationRuleOptions, queries []SecurityMonitoringSignalRuleQuery, complianceSignalOptions CloudConfigurationRuleComplianceSignalOptions, ) *SecurityMonitoringRuleValidatePayload`

NewSecurityMonitoringRuleValidatePayload instantiates a new SecurityMonitoringRuleValidatePayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleValidatePayloadWithDefaults

`func NewSecurityMonitoringRuleValidatePayloadWithDefaults() *SecurityMonitoringRuleValidatePayload`

NewSecurityMonitoringRuleValidatePayloadWithDefaults instantiates a new SecurityMonitoringRuleValidatePayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCalculatedFields

`func (o *SecurityMonitoringRuleValidatePayload) GetCalculatedFields() []CalculatedField`

GetCalculatedFields returns the CalculatedFields field if non-nil, zero value otherwise.

### GetCalculatedFieldsOk

`func (o *SecurityMonitoringRuleValidatePayload) GetCalculatedFieldsOk() (*[]CalculatedField, bool)`

GetCalculatedFieldsOk returns a tuple with the CalculatedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalculatedFields

`func (o *SecurityMonitoringRuleValidatePayload) SetCalculatedFields(v []CalculatedField)`

SetCalculatedFields sets CalculatedFields field to given value.

### HasCalculatedFields

`func (o *SecurityMonitoringRuleValidatePayload) HasCalculatedFields() bool`

HasCalculatedFields returns a boolean if a field has been set.

### GetCases

`func (o *SecurityMonitoringRuleValidatePayload) GetCases() []CloudConfigurationRuleCaseCreate`

GetCases returns the Cases field if non-nil, zero value otherwise.

### GetCasesOk

`func (o *SecurityMonitoringRuleValidatePayload) GetCasesOk() (*[]CloudConfigurationRuleCaseCreate, bool)`

GetCasesOk returns a tuple with the Cases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCases

`func (o *SecurityMonitoringRuleValidatePayload) SetCases(v []CloudConfigurationRuleCaseCreate)`

SetCases sets Cases field to given value.


### GetCustomMessage

`func (o *SecurityMonitoringRuleValidatePayload) GetCustomMessage() string`

GetCustomMessage returns the CustomMessage field if non-nil, zero value otherwise.

### GetCustomMessageOk

`func (o *SecurityMonitoringRuleValidatePayload) GetCustomMessageOk() (*string, bool)`

GetCustomMessageOk returns a tuple with the CustomMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomMessage

`func (o *SecurityMonitoringRuleValidatePayload) SetCustomMessage(v string)`

SetCustomMessage sets CustomMessage field to given value.

### HasCustomMessage

`func (o *SecurityMonitoringRuleValidatePayload) HasCustomMessage() bool`

HasCustomMessage returns a boolean if a field has been set.

### GetCustomName

`func (o *SecurityMonitoringRuleValidatePayload) GetCustomName() string`

GetCustomName returns the CustomName field if non-nil, zero value otherwise.

### GetCustomNameOk

`func (o *SecurityMonitoringRuleValidatePayload) GetCustomNameOk() (*string, bool)`

GetCustomNameOk returns a tuple with the CustomName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomName

`func (o *SecurityMonitoringRuleValidatePayload) SetCustomName(v string)`

SetCustomName sets CustomName field to given value.

### HasCustomName

`func (o *SecurityMonitoringRuleValidatePayload) HasCustomName() bool`

HasCustomName returns a boolean if a field has been set.

### GetFilters

`func (o *SecurityMonitoringRuleValidatePayload) GetFilters() []SecurityMonitoringFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *SecurityMonitoringRuleValidatePayload) GetFiltersOk() (*[]SecurityMonitoringFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *SecurityMonitoringRuleValidatePayload) SetFilters(v []SecurityMonitoringFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *SecurityMonitoringRuleValidatePayload) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetGroupSignalsBy

`func (o *SecurityMonitoringRuleValidatePayload) GetGroupSignalsBy() []string`

GetGroupSignalsBy returns the GroupSignalsBy field if non-nil, zero value otherwise.

### GetGroupSignalsByOk

`func (o *SecurityMonitoringRuleValidatePayload) GetGroupSignalsByOk() (*[]string, bool)`

GetGroupSignalsByOk returns a tuple with the GroupSignalsBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupSignalsBy

`func (o *SecurityMonitoringRuleValidatePayload) SetGroupSignalsBy(v []string)`

SetGroupSignalsBy sets GroupSignalsBy field to given value.

### HasGroupSignalsBy

`func (o *SecurityMonitoringRuleValidatePayload) HasGroupSignalsBy() bool`

HasGroupSignalsBy returns a boolean if a field has been set.

### GetHasExtendedTitle

`func (o *SecurityMonitoringRuleValidatePayload) GetHasExtendedTitle() bool`

GetHasExtendedTitle returns the HasExtendedTitle field if non-nil, zero value otherwise.

### GetHasExtendedTitleOk

`func (o *SecurityMonitoringRuleValidatePayload) GetHasExtendedTitleOk() (*bool, bool)`

GetHasExtendedTitleOk returns a tuple with the HasExtendedTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasExtendedTitle

`func (o *SecurityMonitoringRuleValidatePayload) SetHasExtendedTitle(v bool)`

SetHasExtendedTitle sets HasExtendedTitle field to given value.

### HasHasExtendedTitle

`func (o *SecurityMonitoringRuleValidatePayload) HasHasExtendedTitle() bool`

HasHasExtendedTitle returns a boolean if a field has been set.

### GetIsEnabled

`func (o *SecurityMonitoringRuleValidatePayload) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *SecurityMonitoringRuleValidatePayload) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *SecurityMonitoringRuleValidatePayload) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.


### GetMessage

`func (o *SecurityMonitoringRuleValidatePayload) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SecurityMonitoringRuleValidatePayload) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SecurityMonitoringRuleValidatePayload) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetName

`func (o *SecurityMonitoringRuleValidatePayload) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringRuleValidatePayload) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringRuleValidatePayload) SetName(v string)`

SetName sets Name field to given value.


### GetOptions

`func (o *SecurityMonitoringRuleValidatePayload) GetOptions() CloudConfigurationRuleOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SecurityMonitoringRuleValidatePayload) GetOptionsOk() (*CloudConfigurationRuleOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SecurityMonitoringRuleValidatePayload) SetOptions(v CloudConfigurationRuleOptions)`

SetOptions sets Options field to given value.


### GetQueries

`func (o *SecurityMonitoringRuleValidatePayload) GetQueries() []SecurityMonitoringSignalRuleQuery`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *SecurityMonitoringRuleValidatePayload) GetQueriesOk() (*[]SecurityMonitoringSignalRuleQuery, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *SecurityMonitoringRuleValidatePayload) SetQueries(v []SecurityMonitoringSignalRuleQuery)`

SetQueries sets Queries field to given value.


### GetReferenceTables

`func (o *SecurityMonitoringRuleValidatePayload) GetReferenceTables() []SecurityMonitoringReferenceTable`

GetReferenceTables returns the ReferenceTables field if non-nil, zero value otherwise.

### GetReferenceTablesOk

`func (o *SecurityMonitoringRuleValidatePayload) GetReferenceTablesOk() (*[]SecurityMonitoringReferenceTable, bool)`

GetReferenceTablesOk returns a tuple with the ReferenceTables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceTables

`func (o *SecurityMonitoringRuleValidatePayload) SetReferenceTables(v []SecurityMonitoringReferenceTable)`

SetReferenceTables sets ReferenceTables field to given value.

### HasReferenceTables

`func (o *SecurityMonitoringRuleValidatePayload) HasReferenceTables() bool`

HasReferenceTables returns a boolean if a field has been set.

### GetSchedulingOptions

`func (o *SecurityMonitoringRuleValidatePayload) GetSchedulingOptions() SecurityMonitoringSchedulingOptions`

GetSchedulingOptions returns the SchedulingOptions field if non-nil, zero value otherwise.

### GetSchedulingOptionsOk

`func (o *SecurityMonitoringRuleValidatePayload) GetSchedulingOptionsOk() (*SecurityMonitoringSchedulingOptions, bool)`

GetSchedulingOptionsOk returns a tuple with the SchedulingOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedulingOptions

`func (o *SecurityMonitoringRuleValidatePayload) SetSchedulingOptions(v SecurityMonitoringSchedulingOptions)`

SetSchedulingOptions sets SchedulingOptions field to given value.

### HasSchedulingOptions

`func (o *SecurityMonitoringRuleValidatePayload) HasSchedulingOptions() bool`

HasSchedulingOptions returns a boolean if a field has been set.

### SetSchedulingOptionsNil

`func (o *SecurityMonitoringRuleValidatePayload) SetSchedulingOptionsNil(b bool)`

 SetSchedulingOptionsNil sets the value for SchedulingOptions to be an explicit nil

### UnsetSchedulingOptions
`func (o *SecurityMonitoringRuleValidatePayload) UnsetSchedulingOptions()`

UnsetSchedulingOptions ensures that no value is present for SchedulingOptions, not even an explicit nil
### GetTags

`func (o *SecurityMonitoringRuleValidatePayload) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SecurityMonitoringRuleValidatePayload) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SecurityMonitoringRuleValidatePayload) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SecurityMonitoringRuleValidatePayload) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetThirdPartyCases

`func (o *SecurityMonitoringRuleValidatePayload) GetThirdPartyCases() []SecurityMonitoringThirdPartyRuleCaseCreate`

GetThirdPartyCases returns the ThirdPartyCases field if non-nil, zero value otherwise.

### GetThirdPartyCasesOk

`func (o *SecurityMonitoringRuleValidatePayload) GetThirdPartyCasesOk() (*[]SecurityMonitoringThirdPartyRuleCaseCreate, bool)`

GetThirdPartyCasesOk returns a tuple with the ThirdPartyCases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThirdPartyCases

`func (o *SecurityMonitoringRuleValidatePayload) SetThirdPartyCases(v []SecurityMonitoringThirdPartyRuleCaseCreate)`

SetThirdPartyCases sets ThirdPartyCases field to given value.

### HasThirdPartyCases

`func (o *SecurityMonitoringRuleValidatePayload) HasThirdPartyCases() bool`

HasThirdPartyCases returns a boolean if a field has been set.

### GetType

`func (o *SecurityMonitoringRuleValidatePayload) GetType() CloudConfigurationRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringRuleValidatePayload) GetTypeOk() (*CloudConfigurationRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringRuleValidatePayload) SetType(v CloudConfigurationRuleType)`

SetType sets Type field to given value.

### HasType

`func (o *SecurityMonitoringRuleValidatePayload) HasType() bool`

HasType returns a boolean if a field has been set.

### GetComplianceSignalOptions

`func (o *SecurityMonitoringRuleValidatePayload) GetComplianceSignalOptions() CloudConfigurationRuleComplianceSignalOptions`

GetComplianceSignalOptions returns the ComplianceSignalOptions field if non-nil, zero value otherwise.

### GetComplianceSignalOptionsOk

`func (o *SecurityMonitoringRuleValidatePayload) GetComplianceSignalOptionsOk() (*CloudConfigurationRuleComplianceSignalOptions, bool)`

GetComplianceSignalOptionsOk returns a tuple with the ComplianceSignalOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceSignalOptions

`func (o *SecurityMonitoringRuleValidatePayload) SetComplianceSignalOptions(v CloudConfigurationRuleComplianceSignalOptions)`

SetComplianceSignalOptions sets ComplianceSignalOptions field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


