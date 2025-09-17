# SecurityMonitoringStandardRulePayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CalculatedFields** | Pointer to [**[]CalculatedField**](CalculatedField.md) | Calculated fields. Only allowed for scheduled rules - in other words, when schedulingOptions is also defined. | [optional] 
**Cases** | [**[]SecurityMonitoringRuleCaseCreate**](SecurityMonitoringRuleCaseCreate.md) | Cases for generating signals. | 
**CustomMessage** | Pointer to **string** | Custom/Overridden message for generated signals (used in case of Default rule update). | [optional] 
**CustomName** | Pointer to **string** | Custom/Overridden name of the rule (used in case of Default rule update). | [optional] 
**Filters** | Pointer to [**[]SecurityMonitoringFilter**](SecurityMonitoringFilter.md) | Additional queries to filter matched events before they are processed. This field is deprecated for log detection, signal correlation, and workload security rules. | [optional] 
**GroupSignalsBy** | Pointer to **[]string** | Additional grouping to perform on top of the existing groups in the query section. Must be a subset of the existing groups. | [optional] 
**HasExtendedTitle** | Pointer to **bool** | Whether the notifications include the triggering group-by values in their title. | [optional] 
**IsEnabled** | **bool** | Whether the rule is enabled. | 
**Message** | **string** | Message for generated signals. | 
**Name** | **string** | The name of the rule. | 
**Options** | [**SecurityMonitoringRuleOptions**](SecurityMonitoringRuleOptions.md) |  | 
**Queries** | [**[]SecurityMonitoringStandardRuleQuery**](SecurityMonitoringStandardRuleQuery.md) | Queries for selecting logs which are part of the rule. | 
**ReferenceTables** | Pointer to [**[]SecurityMonitoringReferenceTable**](SecurityMonitoringReferenceTable.md) | Reference tables for the rule. | [optional] 
**SchedulingOptions** | Pointer to [**NullableSecurityMonitoringSchedulingOptions**](SecurityMonitoringSchedulingOptions.md) |  | [optional] 
**Tags** | Pointer to **[]string** | Tags for generated signals. | [optional] 
**ThirdPartyCases** | Pointer to [**[]SecurityMonitoringThirdPartyRuleCaseCreate**](SecurityMonitoringThirdPartyRuleCaseCreate.md) | Cases for generating signals from third-party rules. Only available for third-party rules. | [optional] 
**Type** | Pointer to [**SecurityMonitoringRuleTypeCreate**](SecurityMonitoringRuleTypeCreate.md) |  | [optional] 

## Methods

### NewSecurityMonitoringStandardRulePayload

`func NewSecurityMonitoringStandardRulePayload(cases []SecurityMonitoringRuleCaseCreate, isEnabled bool, message string, name string, options SecurityMonitoringRuleOptions, queries []SecurityMonitoringStandardRuleQuery, ) *SecurityMonitoringStandardRulePayload`

NewSecurityMonitoringStandardRulePayload instantiates a new SecurityMonitoringStandardRulePayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringStandardRulePayloadWithDefaults

`func NewSecurityMonitoringStandardRulePayloadWithDefaults() *SecurityMonitoringStandardRulePayload`

NewSecurityMonitoringStandardRulePayloadWithDefaults instantiates a new SecurityMonitoringStandardRulePayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCalculatedFields

`func (o *SecurityMonitoringStandardRulePayload) GetCalculatedFields() []CalculatedField`

GetCalculatedFields returns the CalculatedFields field if non-nil, zero value otherwise.

### GetCalculatedFieldsOk

`func (o *SecurityMonitoringStandardRulePayload) GetCalculatedFieldsOk() (*[]CalculatedField, bool)`

GetCalculatedFieldsOk returns a tuple with the CalculatedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalculatedFields

`func (o *SecurityMonitoringStandardRulePayload) SetCalculatedFields(v []CalculatedField)`

SetCalculatedFields sets CalculatedFields field to given value.

### HasCalculatedFields

`func (o *SecurityMonitoringStandardRulePayload) HasCalculatedFields() bool`

HasCalculatedFields returns a boolean if a field has been set.

### GetCases

`func (o *SecurityMonitoringStandardRulePayload) GetCases() []SecurityMonitoringRuleCaseCreate`

GetCases returns the Cases field if non-nil, zero value otherwise.

### GetCasesOk

`func (o *SecurityMonitoringStandardRulePayload) GetCasesOk() (*[]SecurityMonitoringRuleCaseCreate, bool)`

GetCasesOk returns a tuple with the Cases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCases

`func (o *SecurityMonitoringStandardRulePayload) SetCases(v []SecurityMonitoringRuleCaseCreate)`

SetCases sets Cases field to given value.


### GetCustomMessage

`func (o *SecurityMonitoringStandardRulePayload) GetCustomMessage() string`

GetCustomMessage returns the CustomMessage field if non-nil, zero value otherwise.

### GetCustomMessageOk

`func (o *SecurityMonitoringStandardRulePayload) GetCustomMessageOk() (*string, bool)`

GetCustomMessageOk returns a tuple with the CustomMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomMessage

`func (o *SecurityMonitoringStandardRulePayload) SetCustomMessage(v string)`

SetCustomMessage sets CustomMessage field to given value.

### HasCustomMessage

`func (o *SecurityMonitoringStandardRulePayload) HasCustomMessage() bool`

HasCustomMessage returns a boolean if a field has been set.

### GetCustomName

`func (o *SecurityMonitoringStandardRulePayload) GetCustomName() string`

GetCustomName returns the CustomName field if non-nil, zero value otherwise.

### GetCustomNameOk

`func (o *SecurityMonitoringStandardRulePayload) GetCustomNameOk() (*string, bool)`

GetCustomNameOk returns a tuple with the CustomName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomName

`func (o *SecurityMonitoringStandardRulePayload) SetCustomName(v string)`

SetCustomName sets CustomName field to given value.

### HasCustomName

`func (o *SecurityMonitoringStandardRulePayload) HasCustomName() bool`

HasCustomName returns a boolean if a field has been set.

### GetFilters

`func (o *SecurityMonitoringStandardRulePayload) GetFilters() []SecurityMonitoringFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *SecurityMonitoringStandardRulePayload) GetFiltersOk() (*[]SecurityMonitoringFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *SecurityMonitoringStandardRulePayload) SetFilters(v []SecurityMonitoringFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *SecurityMonitoringStandardRulePayload) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetGroupSignalsBy

`func (o *SecurityMonitoringStandardRulePayload) GetGroupSignalsBy() []string`

GetGroupSignalsBy returns the GroupSignalsBy field if non-nil, zero value otherwise.

### GetGroupSignalsByOk

`func (o *SecurityMonitoringStandardRulePayload) GetGroupSignalsByOk() (*[]string, bool)`

GetGroupSignalsByOk returns a tuple with the GroupSignalsBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupSignalsBy

`func (o *SecurityMonitoringStandardRulePayload) SetGroupSignalsBy(v []string)`

SetGroupSignalsBy sets GroupSignalsBy field to given value.

### HasGroupSignalsBy

`func (o *SecurityMonitoringStandardRulePayload) HasGroupSignalsBy() bool`

HasGroupSignalsBy returns a boolean if a field has been set.

### GetHasExtendedTitle

`func (o *SecurityMonitoringStandardRulePayload) GetHasExtendedTitle() bool`

GetHasExtendedTitle returns the HasExtendedTitle field if non-nil, zero value otherwise.

### GetHasExtendedTitleOk

`func (o *SecurityMonitoringStandardRulePayload) GetHasExtendedTitleOk() (*bool, bool)`

GetHasExtendedTitleOk returns a tuple with the HasExtendedTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasExtendedTitle

`func (o *SecurityMonitoringStandardRulePayload) SetHasExtendedTitle(v bool)`

SetHasExtendedTitle sets HasExtendedTitle field to given value.

### HasHasExtendedTitle

`func (o *SecurityMonitoringStandardRulePayload) HasHasExtendedTitle() bool`

HasHasExtendedTitle returns a boolean if a field has been set.

### GetIsEnabled

`func (o *SecurityMonitoringStandardRulePayload) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *SecurityMonitoringStandardRulePayload) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *SecurityMonitoringStandardRulePayload) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.


### GetMessage

`func (o *SecurityMonitoringStandardRulePayload) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SecurityMonitoringStandardRulePayload) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SecurityMonitoringStandardRulePayload) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetName

`func (o *SecurityMonitoringStandardRulePayload) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringStandardRulePayload) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringStandardRulePayload) SetName(v string)`

SetName sets Name field to given value.


### GetOptions

`func (o *SecurityMonitoringStandardRulePayload) GetOptions() SecurityMonitoringRuleOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SecurityMonitoringStandardRulePayload) GetOptionsOk() (*SecurityMonitoringRuleOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SecurityMonitoringStandardRulePayload) SetOptions(v SecurityMonitoringRuleOptions)`

SetOptions sets Options field to given value.


### GetQueries

`func (o *SecurityMonitoringStandardRulePayload) GetQueries() []SecurityMonitoringStandardRuleQuery`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *SecurityMonitoringStandardRulePayload) GetQueriesOk() (*[]SecurityMonitoringStandardRuleQuery, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *SecurityMonitoringStandardRulePayload) SetQueries(v []SecurityMonitoringStandardRuleQuery)`

SetQueries sets Queries field to given value.


### GetReferenceTables

`func (o *SecurityMonitoringStandardRulePayload) GetReferenceTables() []SecurityMonitoringReferenceTable`

GetReferenceTables returns the ReferenceTables field if non-nil, zero value otherwise.

### GetReferenceTablesOk

`func (o *SecurityMonitoringStandardRulePayload) GetReferenceTablesOk() (*[]SecurityMonitoringReferenceTable, bool)`

GetReferenceTablesOk returns a tuple with the ReferenceTables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceTables

`func (o *SecurityMonitoringStandardRulePayload) SetReferenceTables(v []SecurityMonitoringReferenceTable)`

SetReferenceTables sets ReferenceTables field to given value.

### HasReferenceTables

`func (o *SecurityMonitoringStandardRulePayload) HasReferenceTables() bool`

HasReferenceTables returns a boolean if a field has been set.

### GetSchedulingOptions

`func (o *SecurityMonitoringStandardRulePayload) GetSchedulingOptions() SecurityMonitoringSchedulingOptions`

GetSchedulingOptions returns the SchedulingOptions field if non-nil, zero value otherwise.

### GetSchedulingOptionsOk

`func (o *SecurityMonitoringStandardRulePayload) GetSchedulingOptionsOk() (*SecurityMonitoringSchedulingOptions, bool)`

GetSchedulingOptionsOk returns a tuple with the SchedulingOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedulingOptions

`func (o *SecurityMonitoringStandardRulePayload) SetSchedulingOptions(v SecurityMonitoringSchedulingOptions)`

SetSchedulingOptions sets SchedulingOptions field to given value.

### HasSchedulingOptions

`func (o *SecurityMonitoringStandardRulePayload) HasSchedulingOptions() bool`

HasSchedulingOptions returns a boolean if a field has been set.

### SetSchedulingOptionsNil

`func (o *SecurityMonitoringStandardRulePayload) SetSchedulingOptionsNil(b bool)`

 SetSchedulingOptionsNil sets the value for SchedulingOptions to be an explicit nil

### UnsetSchedulingOptions
`func (o *SecurityMonitoringStandardRulePayload) UnsetSchedulingOptions()`

UnsetSchedulingOptions ensures that no value is present for SchedulingOptions, not even an explicit nil
### GetTags

`func (o *SecurityMonitoringStandardRulePayload) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SecurityMonitoringStandardRulePayload) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SecurityMonitoringStandardRulePayload) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SecurityMonitoringStandardRulePayload) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetThirdPartyCases

`func (o *SecurityMonitoringStandardRulePayload) GetThirdPartyCases() []SecurityMonitoringThirdPartyRuleCaseCreate`

GetThirdPartyCases returns the ThirdPartyCases field if non-nil, zero value otherwise.

### GetThirdPartyCasesOk

`func (o *SecurityMonitoringStandardRulePayload) GetThirdPartyCasesOk() (*[]SecurityMonitoringThirdPartyRuleCaseCreate, bool)`

GetThirdPartyCasesOk returns a tuple with the ThirdPartyCases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThirdPartyCases

`func (o *SecurityMonitoringStandardRulePayload) SetThirdPartyCases(v []SecurityMonitoringThirdPartyRuleCaseCreate)`

SetThirdPartyCases sets ThirdPartyCases field to given value.

### HasThirdPartyCases

`func (o *SecurityMonitoringStandardRulePayload) HasThirdPartyCases() bool`

HasThirdPartyCases returns a boolean if a field has been set.

### GetType

`func (o *SecurityMonitoringStandardRulePayload) GetType() SecurityMonitoringRuleTypeCreate`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringStandardRulePayload) GetTypeOk() (*SecurityMonitoringRuleTypeCreate, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringStandardRulePayload) SetType(v SecurityMonitoringRuleTypeCreate)`

SetType sets Type field to given value.

### HasType

`func (o *SecurityMonitoringStandardRulePayload) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


