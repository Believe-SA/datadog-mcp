# SecurityMonitoringRuleCreatePayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CalculatedFields** | Pointer to [**[]CalculatedField**](CalculatedField.md) | Calculated fields. Only allowed for scheduled rules - in other words, when schedulingOptions is also defined. | [optional] 
**Cases** | [**[]CloudConfigurationRuleCaseCreate**](CloudConfigurationRuleCaseCreate.md) | Description of generated findings and signals (severity and channels to be notified in case of a signal). Must contain exactly one item.  | 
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

### NewSecurityMonitoringRuleCreatePayload

`func NewSecurityMonitoringRuleCreatePayload(cases []CloudConfigurationRuleCaseCreate, isEnabled bool, message string, name string, options CloudConfigurationRuleOptions, queries []SecurityMonitoringSignalRuleQuery, complianceSignalOptions CloudConfigurationRuleComplianceSignalOptions, ) *SecurityMonitoringRuleCreatePayload`

NewSecurityMonitoringRuleCreatePayload instantiates a new SecurityMonitoringRuleCreatePayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleCreatePayloadWithDefaults

`func NewSecurityMonitoringRuleCreatePayloadWithDefaults() *SecurityMonitoringRuleCreatePayload`

NewSecurityMonitoringRuleCreatePayloadWithDefaults instantiates a new SecurityMonitoringRuleCreatePayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCalculatedFields

`func (o *SecurityMonitoringRuleCreatePayload) GetCalculatedFields() []CalculatedField`

GetCalculatedFields returns the CalculatedFields field if non-nil, zero value otherwise.

### GetCalculatedFieldsOk

`func (o *SecurityMonitoringRuleCreatePayload) GetCalculatedFieldsOk() (*[]CalculatedField, bool)`

GetCalculatedFieldsOk returns a tuple with the CalculatedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalculatedFields

`func (o *SecurityMonitoringRuleCreatePayload) SetCalculatedFields(v []CalculatedField)`

SetCalculatedFields sets CalculatedFields field to given value.

### HasCalculatedFields

`func (o *SecurityMonitoringRuleCreatePayload) HasCalculatedFields() bool`

HasCalculatedFields returns a boolean if a field has been set.

### GetCases

`func (o *SecurityMonitoringRuleCreatePayload) GetCases() []CloudConfigurationRuleCaseCreate`

GetCases returns the Cases field if non-nil, zero value otherwise.

### GetCasesOk

`func (o *SecurityMonitoringRuleCreatePayload) GetCasesOk() (*[]CloudConfigurationRuleCaseCreate, bool)`

GetCasesOk returns a tuple with the Cases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCases

`func (o *SecurityMonitoringRuleCreatePayload) SetCases(v []CloudConfigurationRuleCaseCreate)`

SetCases sets Cases field to given value.


### GetFilters

`func (o *SecurityMonitoringRuleCreatePayload) GetFilters() []SecurityMonitoringFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *SecurityMonitoringRuleCreatePayload) GetFiltersOk() (*[]SecurityMonitoringFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *SecurityMonitoringRuleCreatePayload) SetFilters(v []SecurityMonitoringFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *SecurityMonitoringRuleCreatePayload) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetGroupSignalsBy

`func (o *SecurityMonitoringRuleCreatePayload) GetGroupSignalsBy() []string`

GetGroupSignalsBy returns the GroupSignalsBy field if non-nil, zero value otherwise.

### GetGroupSignalsByOk

`func (o *SecurityMonitoringRuleCreatePayload) GetGroupSignalsByOk() (*[]string, bool)`

GetGroupSignalsByOk returns a tuple with the GroupSignalsBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupSignalsBy

`func (o *SecurityMonitoringRuleCreatePayload) SetGroupSignalsBy(v []string)`

SetGroupSignalsBy sets GroupSignalsBy field to given value.

### HasGroupSignalsBy

`func (o *SecurityMonitoringRuleCreatePayload) HasGroupSignalsBy() bool`

HasGroupSignalsBy returns a boolean if a field has been set.

### GetHasExtendedTitle

`func (o *SecurityMonitoringRuleCreatePayload) GetHasExtendedTitle() bool`

GetHasExtendedTitle returns the HasExtendedTitle field if non-nil, zero value otherwise.

### GetHasExtendedTitleOk

`func (o *SecurityMonitoringRuleCreatePayload) GetHasExtendedTitleOk() (*bool, bool)`

GetHasExtendedTitleOk returns a tuple with the HasExtendedTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasExtendedTitle

`func (o *SecurityMonitoringRuleCreatePayload) SetHasExtendedTitle(v bool)`

SetHasExtendedTitle sets HasExtendedTitle field to given value.

### HasHasExtendedTitle

`func (o *SecurityMonitoringRuleCreatePayload) HasHasExtendedTitle() bool`

HasHasExtendedTitle returns a boolean if a field has been set.

### GetIsEnabled

`func (o *SecurityMonitoringRuleCreatePayload) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *SecurityMonitoringRuleCreatePayload) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *SecurityMonitoringRuleCreatePayload) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.


### GetMessage

`func (o *SecurityMonitoringRuleCreatePayload) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SecurityMonitoringRuleCreatePayload) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SecurityMonitoringRuleCreatePayload) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetName

`func (o *SecurityMonitoringRuleCreatePayload) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringRuleCreatePayload) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringRuleCreatePayload) SetName(v string)`

SetName sets Name field to given value.


### GetOptions

`func (o *SecurityMonitoringRuleCreatePayload) GetOptions() CloudConfigurationRuleOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SecurityMonitoringRuleCreatePayload) GetOptionsOk() (*CloudConfigurationRuleOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SecurityMonitoringRuleCreatePayload) SetOptions(v CloudConfigurationRuleOptions)`

SetOptions sets Options field to given value.


### GetQueries

`func (o *SecurityMonitoringRuleCreatePayload) GetQueries() []SecurityMonitoringSignalRuleQuery`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *SecurityMonitoringRuleCreatePayload) GetQueriesOk() (*[]SecurityMonitoringSignalRuleQuery, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *SecurityMonitoringRuleCreatePayload) SetQueries(v []SecurityMonitoringSignalRuleQuery)`

SetQueries sets Queries field to given value.


### GetReferenceTables

`func (o *SecurityMonitoringRuleCreatePayload) GetReferenceTables() []SecurityMonitoringReferenceTable`

GetReferenceTables returns the ReferenceTables field if non-nil, zero value otherwise.

### GetReferenceTablesOk

`func (o *SecurityMonitoringRuleCreatePayload) GetReferenceTablesOk() (*[]SecurityMonitoringReferenceTable, bool)`

GetReferenceTablesOk returns a tuple with the ReferenceTables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceTables

`func (o *SecurityMonitoringRuleCreatePayload) SetReferenceTables(v []SecurityMonitoringReferenceTable)`

SetReferenceTables sets ReferenceTables field to given value.

### HasReferenceTables

`func (o *SecurityMonitoringRuleCreatePayload) HasReferenceTables() bool`

HasReferenceTables returns a boolean if a field has been set.

### GetSchedulingOptions

`func (o *SecurityMonitoringRuleCreatePayload) GetSchedulingOptions() SecurityMonitoringSchedulingOptions`

GetSchedulingOptions returns the SchedulingOptions field if non-nil, zero value otherwise.

### GetSchedulingOptionsOk

`func (o *SecurityMonitoringRuleCreatePayload) GetSchedulingOptionsOk() (*SecurityMonitoringSchedulingOptions, bool)`

GetSchedulingOptionsOk returns a tuple with the SchedulingOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedulingOptions

`func (o *SecurityMonitoringRuleCreatePayload) SetSchedulingOptions(v SecurityMonitoringSchedulingOptions)`

SetSchedulingOptions sets SchedulingOptions field to given value.

### HasSchedulingOptions

`func (o *SecurityMonitoringRuleCreatePayload) HasSchedulingOptions() bool`

HasSchedulingOptions returns a boolean if a field has been set.

### SetSchedulingOptionsNil

`func (o *SecurityMonitoringRuleCreatePayload) SetSchedulingOptionsNil(b bool)`

 SetSchedulingOptionsNil sets the value for SchedulingOptions to be an explicit nil

### UnsetSchedulingOptions
`func (o *SecurityMonitoringRuleCreatePayload) UnsetSchedulingOptions()`

UnsetSchedulingOptions ensures that no value is present for SchedulingOptions, not even an explicit nil
### GetTags

`func (o *SecurityMonitoringRuleCreatePayload) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SecurityMonitoringRuleCreatePayload) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SecurityMonitoringRuleCreatePayload) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SecurityMonitoringRuleCreatePayload) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetThirdPartyCases

`func (o *SecurityMonitoringRuleCreatePayload) GetThirdPartyCases() []SecurityMonitoringThirdPartyRuleCaseCreate`

GetThirdPartyCases returns the ThirdPartyCases field if non-nil, zero value otherwise.

### GetThirdPartyCasesOk

`func (o *SecurityMonitoringRuleCreatePayload) GetThirdPartyCasesOk() (*[]SecurityMonitoringThirdPartyRuleCaseCreate, bool)`

GetThirdPartyCasesOk returns a tuple with the ThirdPartyCases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThirdPartyCases

`func (o *SecurityMonitoringRuleCreatePayload) SetThirdPartyCases(v []SecurityMonitoringThirdPartyRuleCaseCreate)`

SetThirdPartyCases sets ThirdPartyCases field to given value.

### HasThirdPartyCases

`func (o *SecurityMonitoringRuleCreatePayload) HasThirdPartyCases() bool`

HasThirdPartyCases returns a boolean if a field has been set.

### GetType

`func (o *SecurityMonitoringRuleCreatePayload) GetType() CloudConfigurationRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringRuleCreatePayload) GetTypeOk() (*CloudConfigurationRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringRuleCreatePayload) SetType(v CloudConfigurationRuleType)`

SetType sets Type field to given value.

### HasType

`func (o *SecurityMonitoringRuleCreatePayload) HasType() bool`

HasType returns a boolean if a field has been set.

### GetComplianceSignalOptions

`func (o *SecurityMonitoringRuleCreatePayload) GetComplianceSignalOptions() CloudConfigurationRuleComplianceSignalOptions`

GetComplianceSignalOptions returns the ComplianceSignalOptions field if non-nil, zero value otherwise.

### GetComplianceSignalOptionsOk

`func (o *SecurityMonitoringRuleCreatePayload) GetComplianceSignalOptionsOk() (*CloudConfigurationRuleComplianceSignalOptions, bool)`

GetComplianceSignalOptionsOk returns a tuple with the ComplianceSignalOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceSignalOptions

`func (o *SecurityMonitoringRuleCreatePayload) SetComplianceSignalOptions(v CloudConfigurationRuleComplianceSignalOptions)`

SetComplianceSignalOptions sets ComplianceSignalOptions field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


