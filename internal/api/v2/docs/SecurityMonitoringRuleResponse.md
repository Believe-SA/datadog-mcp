# SecurityMonitoringRuleResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CalculatedFields** | Pointer to [**[]CalculatedField**](CalculatedField.md) | Calculated fields. Only allowed for scheduled rules - in other words, when schedulingOptions is also defined. | [optional] 
**Cases** | Pointer to [**[]SecurityMonitoringRuleCase**](SecurityMonitoringRuleCase.md) | Cases for generating signals. | [optional] 
**ComplianceSignalOptions** | Pointer to [**CloudConfigurationRuleComplianceSignalOptions**](CloudConfigurationRuleComplianceSignalOptions.md) |  | [optional] 
**CreatedAt** | Pointer to **int64** | When the rule was created, timestamp in milliseconds. | [optional] 
**CreationAuthorId** | Pointer to **int64** | User ID of the user who created the rule. | [optional] 
**CustomMessage** | Pointer to **string** | Custom/Overridden message for generated signals (used in case of Default rule update). | [optional] 
**CustomName** | Pointer to **string** | Custom/Overridden name of the rule (used in case of Default rule update). | [optional] 
**DefaultTags** | Pointer to **[]string** | Default Tags for default rules (included in tags) | [optional] 
**DeprecationDate** | Pointer to **int64** | When the rule will be deprecated, timestamp in milliseconds. | [optional] 
**Filters** | Pointer to [**[]SecurityMonitoringFilter**](SecurityMonitoringFilter.md) | Additional queries to filter matched events before they are processed. This field is deprecated for log detection, signal correlation, and workload security rules. | [optional] 
**GroupSignalsBy** | Pointer to **[]string** | Additional grouping to perform on top of the existing groups in the query section. Must be a subset of the existing groups. | [optional] 
**HasExtendedTitle** | Pointer to **bool** | Whether the notifications include the triggering group-by values in their title. | [optional] 
**Id** | Pointer to **string** | The ID of the rule. | [optional] 
**IsDefault** | Pointer to **bool** | Whether the rule is included by default. | [optional] 
**IsDeleted** | Pointer to **bool** | Whether the rule has been deleted. | [optional] 
**IsEnabled** | Pointer to **bool** | Whether the rule is enabled. | [optional] 
**Message** | Pointer to **string** | Message for generated signals. | [optional] 
**Name** | Pointer to **string** | The name of the rule. | [optional] 
**Options** | Pointer to [**SecurityMonitoringRuleOptions**](SecurityMonitoringRuleOptions.md) |  | [optional] 
**Queries** | Pointer to [**[]SecurityMonitoringSignalRuleResponseQuery**](SecurityMonitoringSignalRuleResponseQuery.md) | Queries for selecting logs which are part of the rule. | [optional] 
**ReferenceTables** | Pointer to [**[]SecurityMonitoringReferenceTable**](SecurityMonitoringReferenceTable.md) | Reference tables for the rule. | [optional] 
**SchedulingOptions** | Pointer to [**NullableSecurityMonitoringSchedulingOptions**](SecurityMonitoringSchedulingOptions.md) |  | [optional] 
**Tags** | Pointer to **[]string** | Tags for generated signals. | [optional] 
**ThirdPartyCases** | Pointer to [**[]SecurityMonitoringThirdPartyRuleCase**](SecurityMonitoringThirdPartyRuleCase.md) | Cases for generating signals from third-party rules. Only available for third-party rules. | [optional] 
**Type** | Pointer to [**SecurityMonitoringSignalRuleType**](SecurityMonitoringSignalRuleType.md) |  | [optional] 
**UpdateAuthorId** | Pointer to **int64** | User ID of the user who updated the rule. | [optional] 
**UpdatedAt** | Pointer to **int64** | The date the rule was last updated, in milliseconds. | [optional] 
**Version** | Pointer to **int64** | The version of the rule. | [optional] 

## Methods

### NewSecurityMonitoringRuleResponse

`func NewSecurityMonitoringRuleResponse() *SecurityMonitoringRuleResponse`

NewSecurityMonitoringRuleResponse instantiates a new SecurityMonitoringRuleResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleResponseWithDefaults

`func NewSecurityMonitoringRuleResponseWithDefaults() *SecurityMonitoringRuleResponse`

NewSecurityMonitoringRuleResponseWithDefaults instantiates a new SecurityMonitoringRuleResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCalculatedFields

`func (o *SecurityMonitoringRuleResponse) GetCalculatedFields() []CalculatedField`

GetCalculatedFields returns the CalculatedFields field if non-nil, zero value otherwise.

### GetCalculatedFieldsOk

`func (o *SecurityMonitoringRuleResponse) GetCalculatedFieldsOk() (*[]CalculatedField, bool)`

GetCalculatedFieldsOk returns a tuple with the CalculatedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalculatedFields

`func (o *SecurityMonitoringRuleResponse) SetCalculatedFields(v []CalculatedField)`

SetCalculatedFields sets CalculatedFields field to given value.

### HasCalculatedFields

`func (o *SecurityMonitoringRuleResponse) HasCalculatedFields() bool`

HasCalculatedFields returns a boolean if a field has been set.

### GetCases

`func (o *SecurityMonitoringRuleResponse) GetCases() []SecurityMonitoringRuleCase`

GetCases returns the Cases field if non-nil, zero value otherwise.

### GetCasesOk

`func (o *SecurityMonitoringRuleResponse) GetCasesOk() (*[]SecurityMonitoringRuleCase, bool)`

GetCasesOk returns a tuple with the Cases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCases

`func (o *SecurityMonitoringRuleResponse) SetCases(v []SecurityMonitoringRuleCase)`

SetCases sets Cases field to given value.

### HasCases

`func (o *SecurityMonitoringRuleResponse) HasCases() bool`

HasCases returns a boolean if a field has been set.

### GetComplianceSignalOptions

`func (o *SecurityMonitoringRuleResponse) GetComplianceSignalOptions() CloudConfigurationRuleComplianceSignalOptions`

GetComplianceSignalOptions returns the ComplianceSignalOptions field if non-nil, zero value otherwise.

### GetComplianceSignalOptionsOk

`func (o *SecurityMonitoringRuleResponse) GetComplianceSignalOptionsOk() (*CloudConfigurationRuleComplianceSignalOptions, bool)`

GetComplianceSignalOptionsOk returns a tuple with the ComplianceSignalOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceSignalOptions

`func (o *SecurityMonitoringRuleResponse) SetComplianceSignalOptions(v CloudConfigurationRuleComplianceSignalOptions)`

SetComplianceSignalOptions sets ComplianceSignalOptions field to given value.

### HasComplianceSignalOptions

`func (o *SecurityMonitoringRuleResponse) HasComplianceSignalOptions() bool`

HasComplianceSignalOptions returns a boolean if a field has been set.

### GetCreatedAt

`func (o *SecurityMonitoringRuleResponse) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *SecurityMonitoringRuleResponse) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *SecurityMonitoringRuleResponse) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *SecurityMonitoringRuleResponse) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreationAuthorId

`func (o *SecurityMonitoringRuleResponse) GetCreationAuthorId() int64`

GetCreationAuthorId returns the CreationAuthorId field if non-nil, zero value otherwise.

### GetCreationAuthorIdOk

`func (o *SecurityMonitoringRuleResponse) GetCreationAuthorIdOk() (*int64, bool)`

GetCreationAuthorIdOk returns a tuple with the CreationAuthorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationAuthorId

`func (o *SecurityMonitoringRuleResponse) SetCreationAuthorId(v int64)`

SetCreationAuthorId sets CreationAuthorId field to given value.

### HasCreationAuthorId

`func (o *SecurityMonitoringRuleResponse) HasCreationAuthorId() bool`

HasCreationAuthorId returns a boolean if a field has been set.

### GetCustomMessage

`func (o *SecurityMonitoringRuleResponse) GetCustomMessage() string`

GetCustomMessage returns the CustomMessage field if non-nil, zero value otherwise.

### GetCustomMessageOk

`func (o *SecurityMonitoringRuleResponse) GetCustomMessageOk() (*string, bool)`

GetCustomMessageOk returns a tuple with the CustomMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomMessage

`func (o *SecurityMonitoringRuleResponse) SetCustomMessage(v string)`

SetCustomMessage sets CustomMessage field to given value.

### HasCustomMessage

`func (o *SecurityMonitoringRuleResponse) HasCustomMessage() bool`

HasCustomMessage returns a boolean if a field has been set.

### GetCustomName

`func (o *SecurityMonitoringRuleResponse) GetCustomName() string`

GetCustomName returns the CustomName field if non-nil, zero value otherwise.

### GetCustomNameOk

`func (o *SecurityMonitoringRuleResponse) GetCustomNameOk() (*string, bool)`

GetCustomNameOk returns a tuple with the CustomName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomName

`func (o *SecurityMonitoringRuleResponse) SetCustomName(v string)`

SetCustomName sets CustomName field to given value.

### HasCustomName

`func (o *SecurityMonitoringRuleResponse) HasCustomName() bool`

HasCustomName returns a boolean if a field has been set.

### GetDefaultTags

`func (o *SecurityMonitoringRuleResponse) GetDefaultTags() []string`

GetDefaultTags returns the DefaultTags field if non-nil, zero value otherwise.

### GetDefaultTagsOk

`func (o *SecurityMonitoringRuleResponse) GetDefaultTagsOk() (*[]string, bool)`

GetDefaultTagsOk returns a tuple with the DefaultTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultTags

`func (o *SecurityMonitoringRuleResponse) SetDefaultTags(v []string)`

SetDefaultTags sets DefaultTags field to given value.

### HasDefaultTags

`func (o *SecurityMonitoringRuleResponse) HasDefaultTags() bool`

HasDefaultTags returns a boolean if a field has been set.

### GetDeprecationDate

`func (o *SecurityMonitoringRuleResponse) GetDeprecationDate() int64`

GetDeprecationDate returns the DeprecationDate field if non-nil, zero value otherwise.

### GetDeprecationDateOk

`func (o *SecurityMonitoringRuleResponse) GetDeprecationDateOk() (*int64, bool)`

GetDeprecationDateOk returns a tuple with the DeprecationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeprecationDate

`func (o *SecurityMonitoringRuleResponse) SetDeprecationDate(v int64)`

SetDeprecationDate sets DeprecationDate field to given value.

### HasDeprecationDate

`func (o *SecurityMonitoringRuleResponse) HasDeprecationDate() bool`

HasDeprecationDate returns a boolean if a field has been set.

### GetFilters

`func (o *SecurityMonitoringRuleResponse) GetFilters() []SecurityMonitoringFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *SecurityMonitoringRuleResponse) GetFiltersOk() (*[]SecurityMonitoringFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *SecurityMonitoringRuleResponse) SetFilters(v []SecurityMonitoringFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *SecurityMonitoringRuleResponse) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetGroupSignalsBy

`func (o *SecurityMonitoringRuleResponse) GetGroupSignalsBy() []string`

GetGroupSignalsBy returns the GroupSignalsBy field if non-nil, zero value otherwise.

### GetGroupSignalsByOk

`func (o *SecurityMonitoringRuleResponse) GetGroupSignalsByOk() (*[]string, bool)`

GetGroupSignalsByOk returns a tuple with the GroupSignalsBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupSignalsBy

`func (o *SecurityMonitoringRuleResponse) SetGroupSignalsBy(v []string)`

SetGroupSignalsBy sets GroupSignalsBy field to given value.

### HasGroupSignalsBy

`func (o *SecurityMonitoringRuleResponse) HasGroupSignalsBy() bool`

HasGroupSignalsBy returns a boolean if a field has been set.

### GetHasExtendedTitle

`func (o *SecurityMonitoringRuleResponse) GetHasExtendedTitle() bool`

GetHasExtendedTitle returns the HasExtendedTitle field if non-nil, zero value otherwise.

### GetHasExtendedTitleOk

`func (o *SecurityMonitoringRuleResponse) GetHasExtendedTitleOk() (*bool, bool)`

GetHasExtendedTitleOk returns a tuple with the HasExtendedTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasExtendedTitle

`func (o *SecurityMonitoringRuleResponse) SetHasExtendedTitle(v bool)`

SetHasExtendedTitle sets HasExtendedTitle field to given value.

### HasHasExtendedTitle

`func (o *SecurityMonitoringRuleResponse) HasHasExtendedTitle() bool`

HasHasExtendedTitle returns a boolean if a field has been set.

### GetId

`func (o *SecurityMonitoringRuleResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SecurityMonitoringRuleResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SecurityMonitoringRuleResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SecurityMonitoringRuleResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIsDefault

`func (o *SecurityMonitoringRuleResponse) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *SecurityMonitoringRuleResponse) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *SecurityMonitoringRuleResponse) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *SecurityMonitoringRuleResponse) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.

### GetIsDeleted

`func (o *SecurityMonitoringRuleResponse) GetIsDeleted() bool`

GetIsDeleted returns the IsDeleted field if non-nil, zero value otherwise.

### GetIsDeletedOk

`func (o *SecurityMonitoringRuleResponse) GetIsDeletedOk() (*bool, bool)`

GetIsDeletedOk returns a tuple with the IsDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDeleted

`func (o *SecurityMonitoringRuleResponse) SetIsDeleted(v bool)`

SetIsDeleted sets IsDeleted field to given value.

### HasIsDeleted

`func (o *SecurityMonitoringRuleResponse) HasIsDeleted() bool`

HasIsDeleted returns a boolean if a field has been set.

### GetIsEnabled

`func (o *SecurityMonitoringRuleResponse) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *SecurityMonitoringRuleResponse) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *SecurityMonitoringRuleResponse) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *SecurityMonitoringRuleResponse) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.

### GetMessage

`func (o *SecurityMonitoringRuleResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SecurityMonitoringRuleResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SecurityMonitoringRuleResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SecurityMonitoringRuleResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringRuleResponse) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringRuleResponse) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringRuleResponse) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringRuleResponse) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOptions

`func (o *SecurityMonitoringRuleResponse) GetOptions() SecurityMonitoringRuleOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SecurityMonitoringRuleResponse) GetOptionsOk() (*SecurityMonitoringRuleOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SecurityMonitoringRuleResponse) SetOptions(v SecurityMonitoringRuleOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *SecurityMonitoringRuleResponse) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetQueries

`func (o *SecurityMonitoringRuleResponse) GetQueries() []SecurityMonitoringSignalRuleResponseQuery`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *SecurityMonitoringRuleResponse) GetQueriesOk() (*[]SecurityMonitoringSignalRuleResponseQuery, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *SecurityMonitoringRuleResponse) SetQueries(v []SecurityMonitoringSignalRuleResponseQuery)`

SetQueries sets Queries field to given value.

### HasQueries

`func (o *SecurityMonitoringRuleResponse) HasQueries() bool`

HasQueries returns a boolean if a field has been set.

### GetReferenceTables

`func (o *SecurityMonitoringRuleResponse) GetReferenceTables() []SecurityMonitoringReferenceTable`

GetReferenceTables returns the ReferenceTables field if non-nil, zero value otherwise.

### GetReferenceTablesOk

`func (o *SecurityMonitoringRuleResponse) GetReferenceTablesOk() (*[]SecurityMonitoringReferenceTable, bool)`

GetReferenceTablesOk returns a tuple with the ReferenceTables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceTables

`func (o *SecurityMonitoringRuleResponse) SetReferenceTables(v []SecurityMonitoringReferenceTable)`

SetReferenceTables sets ReferenceTables field to given value.

### HasReferenceTables

`func (o *SecurityMonitoringRuleResponse) HasReferenceTables() bool`

HasReferenceTables returns a boolean if a field has been set.

### GetSchedulingOptions

`func (o *SecurityMonitoringRuleResponse) GetSchedulingOptions() SecurityMonitoringSchedulingOptions`

GetSchedulingOptions returns the SchedulingOptions field if non-nil, zero value otherwise.

### GetSchedulingOptionsOk

`func (o *SecurityMonitoringRuleResponse) GetSchedulingOptionsOk() (*SecurityMonitoringSchedulingOptions, bool)`

GetSchedulingOptionsOk returns a tuple with the SchedulingOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedulingOptions

`func (o *SecurityMonitoringRuleResponse) SetSchedulingOptions(v SecurityMonitoringSchedulingOptions)`

SetSchedulingOptions sets SchedulingOptions field to given value.

### HasSchedulingOptions

`func (o *SecurityMonitoringRuleResponse) HasSchedulingOptions() bool`

HasSchedulingOptions returns a boolean if a field has been set.

### SetSchedulingOptionsNil

`func (o *SecurityMonitoringRuleResponse) SetSchedulingOptionsNil(b bool)`

 SetSchedulingOptionsNil sets the value for SchedulingOptions to be an explicit nil

### UnsetSchedulingOptions
`func (o *SecurityMonitoringRuleResponse) UnsetSchedulingOptions()`

UnsetSchedulingOptions ensures that no value is present for SchedulingOptions, not even an explicit nil
### GetTags

`func (o *SecurityMonitoringRuleResponse) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SecurityMonitoringRuleResponse) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SecurityMonitoringRuleResponse) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SecurityMonitoringRuleResponse) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetThirdPartyCases

`func (o *SecurityMonitoringRuleResponse) GetThirdPartyCases() []SecurityMonitoringThirdPartyRuleCase`

GetThirdPartyCases returns the ThirdPartyCases field if non-nil, zero value otherwise.

### GetThirdPartyCasesOk

`func (o *SecurityMonitoringRuleResponse) GetThirdPartyCasesOk() (*[]SecurityMonitoringThirdPartyRuleCase, bool)`

GetThirdPartyCasesOk returns a tuple with the ThirdPartyCases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThirdPartyCases

`func (o *SecurityMonitoringRuleResponse) SetThirdPartyCases(v []SecurityMonitoringThirdPartyRuleCase)`

SetThirdPartyCases sets ThirdPartyCases field to given value.

### HasThirdPartyCases

`func (o *SecurityMonitoringRuleResponse) HasThirdPartyCases() bool`

HasThirdPartyCases returns a boolean if a field has been set.

### GetType

`func (o *SecurityMonitoringRuleResponse) GetType() SecurityMonitoringSignalRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringRuleResponse) GetTypeOk() (*SecurityMonitoringSignalRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringRuleResponse) SetType(v SecurityMonitoringSignalRuleType)`

SetType sets Type field to given value.

### HasType

`func (o *SecurityMonitoringRuleResponse) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUpdateAuthorId

`func (o *SecurityMonitoringRuleResponse) GetUpdateAuthorId() int64`

GetUpdateAuthorId returns the UpdateAuthorId field if non-nil, zero value otherwise.

### GetUpdateAuthorIdOk

`func (o *SecurityMonitoringRuleResponse) GetUpdateAuthorIdOk() (*int64, bool)`

GetUpdateAuthorIdOk returns a tuple with the UpdateAuthorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateAuthorId

`func (o *SecurityMonitoringRuleResponse) SetUpdateAuthorId(v int64)`

SetUpdateAuthorId sets UpdateAuthorId field to given value.

### HasUpdateAuthorId

`func (o *SecurityMonitoringRuleResponse) HasUpdateAuthorId() bool`

HasUpdateAuthorId returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *SecurityMonitoringRuleResponse) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *SecurityMonitoringRuleResponse) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *SecurityMonitoringRuleResponse) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *SecurityMonitoringRuleResponse) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetVersion

`func (o *SecurityMonitoringRuleResponse) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SecurityMonitoringRuleResponse) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SecurityMonitoringRuleResponse) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SecurityMonitoringRuleResponse) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


