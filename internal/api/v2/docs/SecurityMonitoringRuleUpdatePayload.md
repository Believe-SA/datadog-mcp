# SecurityMonitoringRuleUpdatePayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CalculatedFields** | Pointer to [**[]CalculatedField**](CalculatedField.md) | Calculated fields. Only allowed for scheduled rules - in other words, when schedulingOptions is also defined. | [optional] 
**Cases** | Pointer to [**[]SecurityMonitoringRuleCase**](SecurityMonitoringRuleCase.md) | Cases for generating signals. | [optional] 
**ComplianceSignalOptions** | Pointer to [**CloudConfigurationRuleComplianceSignalOptions**](CloudConfigurationRuleComplianceSignalOptions.md) |  | [optional] 
**CustomMessage** | Pointer to **string** | Custom/Overridden Message for generated signals (used in case of Default rule update). | [optional] 
**CustomName** | Pointer to **string** | Custom/Overridden name (used in case of Default rule update). | [optional] 
**Filters** | Pointer to [**[]SecurityMonitoringFilter**](SecurityMonitoringFilter.md) | Additional queries to filter matched events before they are processed. This field is deprecated for log detection, signal correlation, and workload security rules. | [optional] 
**GroupSignalsBy** | Pointer to **[]string** | Additional grouping to perform on top of the existing groups in the query section. Must be a subset of the existing groups. | [optional] 
**HasExtendedTitle** | Pointer to **bool** | Whether the notifications include the triggering group-by values in their title. | [optional] 
**IsEnabled** | Pointer to **bool** | Whether the rule is enabled. | [optional] 
**Message** | Pointer to **string** | Message for generated signals. | [optional] 
**Name** | Pointer to **string** | Name of the rule. | [optional] 
**Options** | Pointer to [**SecurityMonitoringRuleOptions**](SecurityMonitoringRuleOptions.md) |  | [optional] 
**Queries** | Pointer to [**[]SecurityMonitoringRuleQuery**](SecurityMonitoringRuleQuery.md) | Queries for selecting logs which are part of the rule. | [optional] 
**ReferenceTables** | Pointer to [**[]SecurityMonitoringReferenceTable**](SecurityMonitoringReferenceTable.md) | Reference tables for the rule. | [optional] 
**SchedulingOptions** | Pointer to [**NullableSecurityMonitoringSchedulingOptions**](SecurityMonitoringSchedulingOptions.md) |  | [optional] 
**Tags** | Pointer to **[]string** | Tags for generated signals. | [optional] 
**ThirdPartyCases** | Pointer to [**[]SecurityMonitoringThirdPartyRuleCase**](SecurityMonitoringThirdPartyRuleCase.md) | Cases for generating signals from third-party rules. Only available for third-party rules. | [optional] 
**Version** | Pointer to **int32** | The version of the rule being updated. | [optional] 

## Methods

### NewSecurityMonitoringRuleUpdatePayload

`func NewSecurityMonitoringRuleUpdatePayload() *SecurityMonitoringRuleUpdatePayload`

NewSecurityMonitoringRuleUpdatePayload instantiates a new SecurityMonitoringRuleUpdatePayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleUpdatePayloadWithDefaults

`func NewSecurityMonitoringRuleUpdatePayloadWithDefaults() *SecurityMonitoringRuleUpdatePayload`

NewSecurityMonitoringRuleUpdatePayloadWithDefaults instantiates a new SecurityMonitoringRuleUpdatePayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCalculatedFields

`func (o *SecurityMonitoringRuleUpdatePayload) GetCalculatedFields() []CalculatedField`

GetCalculatedFields returns the CalculatedFields field if non-nil, zero value otherwise.

### GetCalculatedFieldsOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetCalculatedFieldsOk() (*[]CalculatedField, bool)`

GetCalculatedFieldsOk returns a tuple with the CalculatedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalculatedFields

`func (o *SecurityMonitoringRuleUpdatePayload) SetCalculatedFields(v []CalculatedField)`

SetCalculatedFields sets CalculatedFields field to given value.

### HasCalculatedFields

`func (o *SecurityMonitoringRuleUpdatePayload) HasCalculatedFields() bool`

HasCalculatedFields returns a boolean if a field has been set.

### GetCases

`func (o *SecurityMonitoringRuleUpdatePayload) GetCases() []SecurityMonitoringRuleCase`

GetCases returns the Cases field if non-nil, zero value otherwise.

### GetCasesOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetCasesOk() (*[]SecurityMonitoringRuleCase, bool)`

GetCasesOk returns a tuple with the Cases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCases

`func (o *SecurityMonitoringRuleUpdatePayload) SetCases(v []SecurityMonitoringRuleCase)`

SetCases sets Cases field to given value.

### HasCases

`func (o *SecurityMonitoringRuleUpdatePayload) HasCases() bool`

HasCases returns a boolean if a field has been set.

### GetComplianceSignalOptions

`func (o *SecurityMonitoringRuleUpdatePayload) GetComplianceSignalOptions() CloudConfigurationRuleComplianceSignalOptions`

GetComplianceSignalOptions returns the ComplianceSignalOptions field if non-nil, zero value otherwise.

### GetComplianceSignalOptionsOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetComplianceSignalOptionsOk() (*CloudConfigurationRuleComplianceSignalOptions, bool)`

GetComplianceSignalOptionsOk returns a tuple with the ComplianceSignalOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceSignalOptions

`func (o *SecurityMonitoringRuleUpdatePayload) SetComplianceSignalOptions(v CloudConfigurationRuleComplianceSignalOptions)`

SetComplianceSignalOptions sets ComplianceSignalOptions field to given value.

### HasComplianceSignalOptions

`func (o *SecurityMonitoringRuleUpdatePayload) HasComplianceSignalOptions() bool`

HasComplianceSignalOptions returns a boolean if a field has been set.

### GetCustomMessage

`func (o *SecurityMonitoringRuleUpdatePayload) GetCustomMessage() string`

GetCustomMessage returns the CustomMessage field if non-nil, zero value otherwise.

### GetCustomMessageOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetCustomMessageOk() (*string, bool)`

GetCustomMessageOk returns a tuple with the CustomMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomMessage

`func (o *SecurityMonitoringRuleUpdatePayload) SetCustomMessage(v string)`

SetCustomMessage sets CustomMessage field to given value.

### HasCustomMessage

`func (o *SecurityMonitoringRuleUpdatePayload) HasCustomMessage() bool`

HasCustomMessage returns a boolean if a field has been set.

### GetCustomName

`func (o *SecurityMonitoringRuleUpdatePayload) GetCustomName() string`

GetCustomName returns the CustomName field if non-nil, zero value otherwise.

### GetCustomNameOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetCustomNameOk() (*string, bool)`

GetCustomNameOk returns a tuple with the CustomName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomName

`func (o *SecurityMonitoringRuleUpdatePayload) SetCustomName(v string)`

SetCustomName sets CustomName field to given value.

### HasCustomName

`func (o *SecurityMonitoringRuleUpdatePayload) HasCustomName() bool`

HasCustomName returns a boolean if a field has been set.

### GetFilters

`func (o *SecurityMonitoringRuleUpdatePayload) GetFilters() []SecurityMonitoringFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetFiltersOk() (*[]SecurityMonitoringFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *SecurityMonitoringRuleUpdatePayload) SetFilters(v []SecurityMonitoringFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *SecurityMonitoringRuleUpdatePayload) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetGroupSignalsBy

`func (o *SecurityMonitoringRuleUpdatePayload) GetGroupSignalsBy() []string`

GetGroupSignalsBy returns the GroupSignalsBy field if non-nil, zero value otherwise.

### GetGroupSignalsByOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetGroupSignalsByOk() (*[]string, bool)`

GetGroupSignalsByOk returns a tuple with the GroupSignalsBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupSignalsBy

`func (o *SecurityMonitoringRuleUpdatePayload) SetGroupSignalsBy(v []string)`

SetGroupSignalsBy sets GroupSignalsBy field to given value.

### HasGroupSignalsBy

`func (o *SecurityMonitoringRuleUpdatePayload) HasGroupSignalsBy() bool`

HasGroupSignalsBy returns a boolean if a field has been set.

### GetHasExtendedTitle

`func (o *SecurityMonitoringRuleUpdatePayload) GetHasExtendedTitle() bool`

GetHasExtendedTitle returns the HasExtendedTitle field if non-nil, zero value otherwise.

### GetHasExtendedTitleOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetHasExtendedTitleOk() (*bool, bool)`

GetHasExtendedTitleOk returns a tuple with the HasExtendedTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasExtendedTitle

`func (o *SecurityMonitoringRuleUpdatePayload) SetHasExtendedTitle(v bool)`

SetHasExtendedTitle sets HasExtendedTitle field to given value.

### HasHasExtendedTitle

`func (o *SecurityMonitoringRuleUpdatePayload) HasHasExtendedTitle() bool`

HasHasExtendedTitle returns a boolean if a field has been set.

### GetIsEnabled

`func (o *SecurityMonitoringRuleUpdatePayload) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *SecurityMonitoringRuleUpdatePayload) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *SecurityMonitoringRuleUpdatePayload) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.

### GetMessage

`func (o *SecurityMonitoringRuleUpdatePayload) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SecurityMonitoringRuleUpdatePayload) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SecurityMonitoringRuleUpdatePayload) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringRuleUpdatePayload) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringRuleUpdatePayload) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringRuleUpdatePayload) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOptions

`func (o *SecurityMonitoringRuleUpdatePayload) GetOptions() SecurityMonitoringRuleOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetOptionsOk() (*SecurityMonitoringRuleOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SecurityMonitoringRuleUpdatePayload) SetOptions(v SecurityMonitoringRuleOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *SecurityMonitoringRuleUpdatePayload) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetQueries

`func (o *SecurityMonitoringRuleUpdatePayload) GetQueries() []SecurityMonitoringRuleQuery`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetQueriesOk() (*[]SecurityMonitoringRuleQuery, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *SecurityMonitoringRuleUpdatePayload) SetQueries(v []SecurityMonitoringRuleQuery)`

SetQueries sets Queries field to given value.

### HasQueries

`func (o *SecurityMonitoringRuleUpdatePayload) HasQueries() bool`

HasQueries returns a boolean if a field has been set.

### GetReferenceTables

`func (o *SecurityMonitoringRuleUpdatePayload) GetReferenceTables() []SecurityMonitoringReferenceTable`

GetReferenceTables returns the ReferenceTables field if non-nil, zero value otherwise.

### GetReferenceTablesOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetReferenceTablesOk() (*[]SecurityMonitoringReferenceTable, bool)`

GetReferenceTablesOk returns a tuple with the ReferenceTables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceTables

`func (o *SecurityMonitoringRuleUpdatePayload) SetReferenceTables(v []SecurityMonitoringReferenceTable)`

SetReferenceTables sets ReferenceTables field to given value.

### HasReferenceTables

`func (o *SecurityMonitoringRuleUpdatePayload) HasReferenceTables() bool`

HasReferenceTables returns a boolean if a field has been set.

### GetSchedulingOptions

`func (o *SecurityMonitoringRuleUpdatePayload) GetSchedulingOptions() SecurityMonitoringSchedulingOptions`

GetSchedulingOptions returns the SchedulingOptions field if non-nil, zero value otherwise.

### GetSchedulingOptionsOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetSchedulingOptionsOk() (*SecurityMonitoringSchedulingOptions, bool)`

GetSchedulingOptionsOk returns a tuple with the SchedulingOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedulingOptions

`func (o *SecurityMonitoringRuleUpdatePayload) SetSchedulingOptions(v SecurityMonitoringSchedulingOptions)`

SetSchedulingOptions sets SchedulingOptions field to given value.

### HasSchedulingOptions

`func (o *SecurityMonitoringRuleUpdatePayload) HasSchedulingOptions() bool`

HasSchedulingOptions returns a boolean if a field has been set.

### SetSchedulingOptionsNil

`func (o *SecurityMonitoringRuleUpdatePayload) SetSchedulingOptionsNil(b bool)`

 SetSchedulingOptionsNil sets the value for SchedulingOptions to be an explicit nil

### UnsetSchedulingOptions
`func (o *SecurityMonitoringRuleUpdatePayload) UnsetSchedulingOptions()`

UnsetSchedulingOptions ensures that no value is present for SchedulingOptions, not even an explicit nil
### GetTags

`func (o *SecurityMonitoringRuleUpdatePayload) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SecurityMonitoringRuleUpdatePayload) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SecurityMonitoringRuleUpdatePayload) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetThirdPartyCases

`func (o *SecurityMonitoringRuleUpdatePayload) GetThirdPartyCases() []SecurityMonitoringThirdPartyRuleCase`

GetThirdPartyCases returns the ThirdPartyCases field if non-nil, zero value otherwise.

### GetThirdPartyCasesOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetThirdPartyCasesOk() (*[]SecurityMonitoringThirdPartyRuleCase, bool)`

GetThirdPartyCasesOk returns a tuple with the ThirdPartyCases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThirdPartyCases

`func (o *SecurityMonitoringRuleUpdatePayload) SetThirdPartyCases(v []SecurityMonitoringThirdPartyRuleCase)`

SetThirdPartyCases sets ThirdPartyCases field to given value.

### HasThirdPartyCases

`func (o *SecurityMonitoringRuleUpdatePayload) HasThirdPartyCases() bool`

HasThirdPartyCases returns a boolean if a field has been set.

### GetVersion

`func (o *SecurityMonitoringRuleUpdatePayload) GetVersion() int32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SecurityMonitoringRuleUpdatePayload) GetVersionOk() (*int32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SecurityMonitoringRuleUpdatePayload) SetVersion(v int32)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SecurityMonitoringRuleUpdatePayload) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


