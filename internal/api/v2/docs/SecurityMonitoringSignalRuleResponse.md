# SecurityMonitoringSignalRuleResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cases** | Pointer to [**[]SecurityMonitoringRuleCase**](SecurityMonitoringRuleCase.md) | Cases for generating signals. | [optional] 
**CreatedAt** | Pointer to **int64** | When the rule was created, timestamp in milliseconds. | [optional] 
**CreationAuthorId** | Pointer to **int64** | User ID of the user who created the rule. | [optional] 
**CustomMessage** | Pointer to **string** | Custom/Overridden message for generated signals (used in case of Default rule update). | [optional] 
**CustomName** | Pointer to **string** | Custom/Overridden name of the rule (used in case of Default rule update). | [optional] 
**DeprecationDate** | Pointer to **int64** | When the rule will be deprecated, timestamp in milliseconds. | [optional] 
**Filters** | Pointer to [**[]SecurityMonitoringFilter**](SecurityMonitoringFilter.md) | Additional queries to filter matched events before they are processed. This field is deprecated for log detection, signal correlation, and workload security rules. | [optional] 
**HasExtendedTitle** | Pointer to **bool** | Whether the notifications include the triggering group-by values in their title. | [optional] 
**Id** | Pointer to **string** | The ID of the rule. | [optional] 
**IsDefault** | Pointer to **bool** | Whether the rule is included by default. | [optional] 
**IsDeleted** | Pointer to **bool** | Whether the rule has been deleted. | [optional] 
**IsEnabled** | Pointer to **bool** | Whether the rule is enabled. | [optional] 
**Message** | Pointer to **string** | Message for generated signals. | [optional] 
**Name** | Pointer to **string** | The name of the rule. | [optional] 
**Options** | Pointer to [**SecurityMonitoringRuleOptions**](SecurityMonitoringRuleOptions.md) |  | [optional] 
**Queries** | Pointer to [**[]SecurityMonitoringSignalRuleResponseQuery**](SecurityMonitoringSignalRuleResponseQuery.md) | Queries for selecting logs which are part of the rule. | [optional] 
**Tags** | Pointer to **[]string** | Tags for generated signals. | [optional] 
**Type** | Pointer to [**SecurityMonitoringSignalRuleType**](SecurityMonitoringSignalRuleType.md) |  | [optional] 
**UpdateAuthorId** | Pointer to **int64** | User ID of the user who updated the rule. | [optional] 
**Version** | Pointer to **int64** | The version of the rule. | [optional] 

## Methods

### NewSecurityMonitoringSignalRuleResponse

`func NewSecurityMonitoringSignalRuleResponse() *SecurityMonitoringSignalRuleResponse`

NewSecurityMonitoringSignalRuleResponse instantiates a new SecurityMonitoringSignalRuleResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSignalRuleResponseWithDefaults

`func NewSecurityMonitoringSignalRuleResponseWithDefaults() *SecurityMonitoringSignalRuleResponse`

NewSecurityMonitoringSignalRuleResponseWithDefaults instantiates a new SecurityMonitoringSignalRuleResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCases

`func (o *SecurityMonitoringSignalRuleResponse) GetCases() []SecurityMonitoringRuleCase`

GetCases returns the Cases field if non-nil, zero value otherwise.

### GetCasesOk

`func (o *SecurityMonitoringSignalRuleResponse) GetCasesOk() (*[]SecurityMonitoringRuleCase, bool)`

GetCasesOk returns a tuple with the Cases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCases

`func (o *SecurityMonitoringSignalRuleResponse) SetCases(v []SecurityMonitoringRuleCase)`

SetCases sets Cases field to given value.

### HasCases

`func (o *SecurityMonitoringSignalRuleResponse) HasCases() bool`

HasCases returns a boolean if a field has been set.

### GetCreatedAt

`func (o *SecurityMonitoringSignalRuleResponse) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *SecurityMonitoringSignalRuleResponse) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *SecurityMonitoringSignalRuleResponse) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *SecurityMonitoringSignalRuleResponse) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreationAuthorId

`func (o *SecurityMonitoringSignalRuleResponse) GetCreationAuthorId() int64`

GetCreationAuthorId returns the CreationAuthorId field if non-nil, zero value otherwise.

### GetCreationAuthorIdOk

`func (o *SecurityMonitoringSignalRuleResponse) GetCreationAuthorIdOk() (*int64, bool)`

GetCreationAuthorIdOk returns a tuple with the CreationAuthorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationAuthorId

`func (o *SecurityMonitoringSignalRuleResponse) SetCreationAuthorId(v int64)`

SetCreationAuthorId sets CreationAuthorId field to given value.

### HasCreationAuthorId

`func (o *SecurityMonitoringSignalRuleResponse) HasCreationAuthorId() bool`

HasCreationAuthorId returns a boolean if a field has been set.

### GetCustomMessage

`func (o *SecurityMonitoringSignalRuleResponse) GetCustomMessage() string`

GetCustomMessage returns the CustomMessage field if non-nil, zero value otherwise.

### GetCustomMessageOk

`func (o *SecurityMonitoringSignalRuleResponse) GetCustomMessageOk() (*string, bool)`

GetCustomMessageOk returns a tuple with the CustomMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomMessage

`func (o *SecurityMonitoringSignalRuleResponse) SetCustomMessage(v string)`

SetCustomMessage sets CustomMessage field to given value.

### HasCustomMessage

`func (o *SecurityMonitoringSignalRuleResponse) HasCustomMessage() bool`

HasCustomMessage returns a boolean if a field has been set.

### GetCustomName

`func (o *SecurityMonitoringSignalRuleResponse) GetCustomName() string`

GetCustomName returns the CustomName field if non-nil, zero value otherwise.

### GetCustomNameOk

`func (o *SecurityMonitoringSignalRuleResponse) GetCustomNameOk() (*string, bool)`

GetCustomNameOk returns a tuple with the CustomName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomName

`func (o *SecurityMonitoringSignalRuleResponse) SetCustomName(v string)`

SetCustomName sets CustomName field to given value.

### HasCustomName

`func (o *SecurityMonitoringSignalRuleResponse) HasCustomName() bool`

HasCustomName returns a boolean if a field has been set.

### GetDeprecationDate

`func (o *SecurityMonitoringSignalRuleResponse) GetDeprecationDate() int64`

GetDeprecationDate returns the DeprecationDate field if non-nil, zero value otherwise.

### GetDeprecationDateOk

`func (o *SecurityMonitoringSignalRuleResponse) GetDeprecationDateOk() (*int64, bool)`

GetDeprecationDateOk returns a tuple with the DeprecationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeprecationDate

`func (o *SecurityMonitoringSignalRuleResponse) SetDeprecationDate(v int64)`

SetDeprecationDate sets DeprecationDate field to given value.

### HasDeprecationDate

`func (o *SecurityMonitoringSignalRuleResponse) HasDeprecationDate() bool`

HasDeprecationDate returns a boolean if a field has been set.

### GetFilters

`func (o *SecurityMonitoringSignalRuleResponse) GetFilters() []SecurityMonitoringFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *SecurityMonitoringSignalRuleResponse) GetFiltersOk() (*[]SecurityMonitoringFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *SecurityMonitoringSignalRuleResponse) SetFilters(v []SecurityMonitoringFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *SecurityMonitoringSignalRuleResponse) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetHasExtendedTitle

`func (o *SecurityMonitoringSignalRuleResponse) GetHasExtendedTitle() bool`

GetHasExtendedTitle returns the HasExtendedTitle field if non-nil, zero value otherwise.

### GetHasExtendedTitleOk

`func (o *SecurityMonitoringSignalRuleResponse) GetHasExtendedTitleOk() (*bool, bool)`

GetHasExtendedTitleOk returns a tuple with the HasExtendedTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasExtendedTitle

`func (o *SecurityMonitoringSignalRuleResponse) SetHasExtendedTitle(v bool)`

SetHasExtendedTitle sets HasExtendedTitle field to given value.

### HasHasExtendedTitle

`func (o *SecurityMonitoringSignalRuleResponse) HasHasExtendedTitle() bool`

HasHasExtendedTitle returns a boolean if a field has been set.

### GetId

`func (o *SecurityMonitoringSignalRuleResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SecurityMonitoringSignalRuleResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SecurityMonitoringSignalRuleResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SecurityMonitoringSignalRuleResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIsDefault

`func (o *SecurityMonitoringSignalRuleResponse) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *SecurityMonitoringSignalRuleResponse) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *SecurityMonitoringSignalRuleResponse) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *SecurityMonitoringSignalRuleResponse) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.

### GetIsDeleted

`func (o *SecurityMonitoringSignalRuleResponse) GetIsDeleted() bool`

GetIsDeleted returns the IsDeleted field if non-nil, zero value otherwise.

### GetIsDeletedOk

`func (o *SecurityMonitoringSignalRuleResponse) GetIsDeletedOk() (*bool, bool)`

GetIsDeletedOk returns a tuple with the IsDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDeleted

`func (o *SecurityMonitoringSignalRuleResponse) SetIsDeleted(v bool)`

SetIsDeleted sets IsDeleted field to given value.

### HasIsDeleted

`func (o *SecurityMonitoringSignalRuleResponse) HasIsDeleted() bool`

HasIsDeleted returns a boolean if a field has been set.

### GetIsEnabled

`func (o *SecurityMonitoringSignalRuleResponse) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *SecurityMonitoringSignalRuleResponse) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *SecurityMonitoringSignalRuleResponse) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *SecurityMonitoringSignalRuleResponse) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.

### GetMessage

`func (o *SecurityMonitoringSignalRuleResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SecurityMonitoringSignalRuleResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SecurityMonitoringSignalRuleResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SecurityMonitoringSignalRuleResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringSignalRuleResponse) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringSignalRuleResponse) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringSignalRuleResponse) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringSignalRuleResponse) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOptions

`func (o *SecurityMonitoringSignalRuleResponse) GetOptions() SecurityMonitoringRuleOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SecurityMonitoringSignalRuleResponse) GetOptionsOk() (*SecurityMonitoringRuleOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SecurityMonitoringSignalRuleResponse) SetOptions(v SecurityMonitoringRuleOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *SecurityMonitoringSignalRuleResponse) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetQueries

`func (o *SecurityMonitoringSignalRuleResponse) GetQueries() []SecurityMonitoringSignalRuleResponseQuery`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *SecurityMonitoringSignalRuleResponse) GetQueriesOk() (*[]SecurityMonitoringSignalRuleResponseQuery, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *SecurityMonitoringSignalRuleResponse) SetQueries(v []SecurityMonitoringSignalRuleResponseQuery)`

SetQueries sets Queries field to given value.

### HasQueries

`func (o *SecurityMonitoringSignalRuleResponse) HasQueries() bool`

HasQueries returns a boolean if a field has been set.

### GetTags

`func (o *SecurityMonitoringSignalRuleResponse) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SecurityMonitoringSignalRuleResponse) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SecurityMonitoringSignalRuleResponse) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SecurityMonitoringSignalRuleResponse) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetType

`func (o *SecurityMonitoringSignalRuleResponse) GetType() SecurityMonitoringSignalRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringSignalRuleResponse) GetTypeOk() (*SecurityMonitoringSignalRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringSignalRuleResponse) SetType(v SecurityMonitoringSignalRuleType)`

SetType sets Type field to given value.

### HasType

`func (o *SecurityMonitoringSignalRuleResponse) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUpdateAuthorId

`func (o *SecurityMonitoringSignalRuleResponse) GetUpdateAuthorId() int64`

GetUpdateAuthorId returns the UpdateAuthorId field if non-nil, zero value otherwise.

### GetUpdateAuthorIdOk

`func (o *SecurityMonitoringSignalRuleResponse) GetUpdateAuthorIdOk() (*int64, bool)`

GetUpdateAuthorIdOk returns a tuple with the UpdateAuthorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateAuthorId

`func (o *SecurityMonitoringSignalRuleResponse) SetUpdateAuthorId(v int64)`

SetUpdateAuthorId sets UpdateAuthorId field to given value.

### HasUpdateAuthorId

`func (o *SecurityMonitoringSignalRuleResponse) HasUpdateAuthorId() bool`

HasUpdateAuthorId returns a boolean if a field has been set.

### GetVersion

`func (o *SecurityMonitoringSignalRuleResponse) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SecurityMonitoringSignalRuleResponse) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SecurityMonitoringSignalRuleResponse) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SecurityMonitoringSignalRuleResponse) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


