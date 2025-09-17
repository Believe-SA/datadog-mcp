# CloudConfigurationRulePayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cases** | [**[]CloudConfigurationRuleCaseCreate**](CloudConfigurationRuleCaseCreate.md) | Description of generated findings and signals (severity and channels to be notified in case of a signal). Must contain exactly one item.  | 
**ComplianceSignalOptions** | [**CloudConfigurationRuleComplianceSignalOptions**](CloudConfigurationRuleComplianceSignalOptions.md) |  | 
**CustomMessage** | Pointer to **string** | Custom/Overridden message for generated signals (used in case of Default rule update). | [optional] 
**CustomName** | Pointer to **string** | Custom/Overridden name of the rule (used in case of Default rule update). | [optional] 
**Filters** | Pointer to [**[]SecurityMonitoringFilter**](SecurityMonitoringFilter.md) | Additional queries to filter matched events before they are processed. | [optional] 
**IsEnabled** | **bool** | Whether the rule is enabled. | 
**Message** | **string** | Message in markdown format for generated findings and signals. | 
**Name** | **string** | The name of the rule. | 
**Options** | [**CloudConfigurationRuleOptions**](CloudConfigurationRuleOptions.md) |  | 
**Tags** | Pointer to **[]string** | Tags for generated findings and signals. | [optional] 
**Type** | Pointer to [**CloudConfigurationRuleType**](CloudConfigurationRuleType.md) |  | [optional] 

## Methods

### NewCloudConfigurationRulePayload

`func NewCloudConfigurationRulePayload(cases []CloudConfigurationRuleCaseCreate, complianceSignalOptions CloudConfigurationRuleComplianceSignalOptions, isEnabled bool, message string, name string, options CloudConfigurationRuleOptions, ) *CloudConfigurationRulePayload`

NewCloudConfigurationRulePayload instantiates a new CloudConfigurationRulePayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudConfigurationRulePayloadWithDefaults

`func NewCloudConfigurationRulePayloadWithDefaults() *CloudConfigurationRulePayload`

NewCloudConfigurationRulePayloadWithDefaults instantiates a new CloudConfigurationRulePayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCases

`func (o *CloudConfigurationRulePayload) GetCases() []CloudConfigurationRuleCaseCreate`

GetCases returns the Cases field if non-nil, zero value otherwise.

### GetCasesOk

`func (o *CloudConfigurationRulePayload) GetCasesOk() (*[]CloudConfigurationRuleCaseCreate, bool)`

GetCasesOk returns a tuple with the Cases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCases

`func (o *CloudConfigurationRulePayload) SetCases(v []CloudConfigurationRuleCaseCreate)`

SetCases sets Cases field to given value.


### GetComplianceSignalOptions

`func (o *CloudConfigurationRulePayload) GetComplianceSignalOptions() CloudConfigurationRuleComplianceSignalOptions`

GetComplianceSignalOptions returns the ComplianceSignalOptions field if non-nil, zero value otherwise.

### GetComplianceSignalOptionsOk

`func (o *CloudConfigurationRulePayload) GetComplianceSignalOptionsOk() (*CloudConfigurationRuleComplianceSignalOptions, bool)`

GetComplianceSignalOptionsOk returns a tuple with the ComplianceSignalOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceSignalOptions

`func (o *CloudConfigurationRulePayload) SetComplianceSignalOptions(v CloudConfigurationRuleComplianceSignalOptions)`

SetComplianceSignalOptions sets ComplianceSignalOptions field to given value.


### GetCustomMessage

`func (o *CloudConfigurationRulePayload) GetCustomMessage() string`

GetCustomMessage returns the CustomMessage field if non-nil, zero value otherwise.

### GetCustomMessageOk

`func (o *CloudConfigurationRulePayload) GetCustomMessageOk() (*string, bool)`

GetCustomMessageOk returns a tuple with the CustomMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomMessage

`func (o *CloudConfigurationRulePayload) SetCustomMessage(v string)`

SetCustomMessage sets CustomMessage field to given value.

### HasCustomMessage

`func (o *CloudConfigurationRulePayload) HasCustomMessage() bool`

HasCustomMessage returns a boolean if a field has been set.

### GetCustomName

`func (o *CloudConfigurationRulePayload) GetCustomName() string`

GetCustomName returns the CustomName field if non-nil, zero value otherwise.

### GetCustomNameOk

`func (o *CloudConfigurationRulePayload) GetCustomNameOk() (*string, bool)`

GetCustomNameOk returns a tuple with the CustomName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomName

`func (o *CloudConfigurationRulePayload) SetCustomName(v string)`

SetCustomName sets CustomName field to given value.

### HasCustomName

`func (o *CloudConfigurationRulePayload) HasCustomName() bool`

HasCustomName returns a boolean if a field has been set.

### GetFilters

`func (o *CloudConfigurationRulePayload) GetFilters() []SecurityMonitoringFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *CloudConfigurationRulePayload) GetFiltersOk() (*[]SecurityMonitoringFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *CloudConfigurationRulePayload) SetFilters(v []SecurityMonitoringFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *CloudConfigurationRulePayload) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetIsEnabled

`func (o *CloudConfigurationRulePayload) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *CloudConfigurationRulePayload) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *CloudConfigurationRulePayload) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.


### GetMessage

`func (o *CloudConfigurationRulePayload) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *CloudConfigurationRulePayload) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *CloudConfigurationRulePayload) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetName

`func (o *CloudConfigurationRulePayload) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloudConfigurationRulePayload) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloudConfigurationRulePayload) SetName(v string)`

SetName sets Name field to given value.


### GetOptions

`func (o *CloudConfigurationRulePayload) GetOptions() CloudConfigurationRuleOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CloudConfigurationRulePayload) GetOptionsOk() (*CloudConfigurationRuleOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CloudConfigurationRulePayload) SetOptions(v CloudConfigurationRuleOptions)`

SetOptions sets Options field to given value.


### GetTags

`func (o *CloudConfigurationRulePayload) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CloudConfigurationRulePayload) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CloudConfigurationRulePayload) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CloudConfigurationRulePayload) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetType

`func (o *CloudConfigurationRulePayload) GetType() CloudConfigurationRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudConfigurationRulePayload) GetTypeOk() (*CloudConfigurationRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudConfigurationRulePayload) SetType(v CloudConfigurationRuleType)`

SetType sets Type field to given value.

### HasType

`func (o *CloudConfigurationRulePayload) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


