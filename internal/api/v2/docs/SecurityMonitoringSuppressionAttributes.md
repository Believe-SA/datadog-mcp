# SecurityMonitoringSuppressionAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreationDate** | Pointer to **int64** | A Unix millisecond timestamp given the creation date of the suppression rule. | [optional] 
**Creator** | Pointer to [**SecurityMonitoringUser**](SecurityMonitoringUser.md) |  | [optional] 
**DataExclusionQuery** | Pointer to **string** | An exclusion query on the input data of the security rules, which could be logs, Agent events, or other types of data based on the security rule. Events matching this query are ignored by any detection rules referenced in the suppression rule. | [optional] 
**Description** | Pointer to **string** | A description for the suppression rule. | [optional] 
**Editable** | Pointer to **bool** | Whether the suppression rule is editable. | [optional] 
**Enabled** | Pointer to **bool** | Whether the suppression rule is enabled. | [optional] 
**ExpirationDate** | Pointer to **int64** | A Unix millisecond timestamp giving an expiration date for the suppression rule. After this date, it won&#39;t suppress signals anymore. | [optional] 
**Name** | Pointer to **string** | The name of the suppression rule. | [optional] 
**RuleQuery** | Pointer to **string** | The rule query of the suppression rule, with the same syntax as the search bar for detection rules. | [optional] 
**StartDate** | Pointer to **int64** | A Unix millisecond timestamp giving the start date for the suppression rule. After this date, it starts suppressing signals. | [optional] 
**SuppressionQuery** | Pointer to **string** | The suppression query of the suppression rule. If a signal matches this query, it is suppressed and not triggered. Same syntax as the queries to search signals in the signal explorer. | [optional] 
**UpdateDate** | Pointer to **int64** | A Unix millisecond timestamp given the update date of the suppression rule. | [optional] 
**Updater** | Pointer to [**SecurityMonitoringUser**](SecurityMonitoringUser.md) |  | [optional] 
**Version** | Pointer to **int32** | The version of the suppression rule; it starts at 1, and is incremented at each update. | [optional] 

## Methods

### NewSecurityMonitoringSuppressionAttributes

`func NewSecurityMonitoringSuppressionAttributes() *SecurityMonitoringSuppressionAttributes`

NewSecurityMonitoringSuppressionAttributes instantiates a new SecurityMonitoringSuppressionAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSuppressionAttributesWithDefaults

`func NewSecurityMonitoringSuppressionAttributesWithDefaults() *SecurityMonitoringSuppressionAttributes`

NewSecurityMonitoringSuppressionAttributesWithDefaults instantiates a new SecurityMonitoringSuppressionAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreationDate

`func (o *SecurityMonitoringSuppressionAttributes) GetCreationDate() int64`

GetCreationDate returns the CreationDate field if non-nil, zero value otherwise.

### GetCreationDateOk

`func (o *SecurityMonitoringSuppressionAttributes) GetCreationDateOk() (*int64, bool)`

GetCreationDateOk returns a tuple with the CreationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationDate

`func (o *SecurityMonitoringSuppressionAttributes) SetCreationDate(v int64)`

SetCreationDate sets CreationDate field to given value.

### HasCreationDate

`func (o *SecurityMonitoringSuppressionAttributes) HasCreationDate() bool`

HasCreationDate returns a boolean if a field has been set.

### GetCreator

`func (o *SecurityMonitoringSuppressionAttributes) GetCreator() SecurityMonitoringUser`

GetCreator returns the Creator field if non-nil, zero value otherwise.

### GetCreatorOk

`func (o *SecurityMonitoringSuppressionAttributes) GetCreatorOk() (*SecurityMonitoringUser, bool)`

GetCreatorOk returns a tuple with the Creator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreator

`func (o *SecurityMonitoringSuppressionAttributes) SetCreator(v SecurityMonitoringUser)`

SetCreator sets Creator field to given value.

### HasCreator

`func (o *SecurityMonitoringSuppressionAttributes) HasCreator() bool`

HasCreator returns a boolean if a field has been set.

### GetDataExclusionQuery

`func (o *SecurityMonitoringSuppressionAttributes) GetDataExclusionQuery() string`

GetDataExclusionQuery returns the DataExclusionQuery field if non-nil, zero value otherwise.

### GetDataExclusionQueryOk

`func (o *SecurityMonitoringSuppressionAttributes) GetDataExclusionQueryOk() (*string, bool)`

GetDataExclusionQueryOk returns a tuple with the DataExclusionQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataExclusionQuery

`func (o *SecurityMonitoringSuppressionAttributes) SetDataExclusionQuery(v string)`

SetDataExclusionQuery sets DataExclusionQuery field to given value.

### HasDataExclusionQuery

`func (o *SecurityMonitoringSuppressionAttributes) HasDataExclusionQuery() bool`

HasDataExclusionQuery returns a boolean if a field has been set.

### GetDescription

`func (o *SecurityMonitoringSuppressionAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SecurityMonitoringSuppressionAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SecurityMonitoringSuppressionAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SecurityMonitoringSuppressionAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEditable

`func (o *SecurityMonitoringSuppressionAttributes) GetEditable() bool`

GetEditable returns the Editable field if non-nil, zero value otherwise.

### GetEditableOk

`func (o *SecurityMonitoringSuppressionAttributes) GetEditableOk() (*bool, bool)`

GetEditableOk returns a tuple with the Editable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditable

`func (o *SecurityMonitoringSuppressionAttributes) SetEditable(v bool)`

SetEditable sets Editable field to given value.

### HasEditable

`func (o *SecurityMonitoringSuppressionAttributes) HasEditable() bool`

HasEditable returns a boolean if a field has been set.

### GetEnabled

`func (o *SecurityMonitoringSuppressionAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SecurityMonitoringSuppressionAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SecurityMonitoringSuppressionAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *SecurityMonitoringSuppressionAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetExpirationDate

`func (o *SecurityMonitoringSuppressionAttributes) GetExpirationDate() int64`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *SecurityMonitoringSuppressionAttributes) GetExpirationDateOk() (*int64, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *SecurityMonitoringSuppressionAttributes) SetExpirationDate(v int64)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *SecurityMonitoringSuppressionAttributes) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringSuppressionAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringSuppressionAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringSuppressionAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringSuppressionAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRuleQuery

`func (o *SecurityMonitoringSuppressionAttributes) GetRuleQuery() string`

GetRuleQuery returns the RuleQuery field if non-nil, zero value otherwise.

### GetRuleQueryOk

`func (o *SecurityMonitoringSuppressionAttributes) GetRuleQueryOk() (*string, bool)`

GetRuleQueryOk returns a tuple with the RuleQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleQuery

`func (o *SecurityMonitoringSuppressionAttributes) SetRuleQuery(v string)`

SetRuleQuery sets RuleQuery field to given value.

### HasRuleQuery

`func (o *SecurityMonitoringSuppressionAttributes) HasRuleQuery() bool`

HasRuleQuery returns a boolean if a field has been set.

### GetStartDate

`func (o *SecurityMonitoringSuppressionAttributes) GetStartDate() int64`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *SecurityMonitoringSuppressionAttributes) GetStartDateOk() (*int64, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *SecurityMonitoringSuppressionAttributes) SetStartDate(v int64)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *SecurityMonitoringSuppressionAttributes) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.

### GetSuppressionQuery

`func (o *SecurityMonitoringSuppressionAttributes) GetSuppressionQuery() string`

GetSuppressionQuery returns the SuppressionQuery field if non-nil, zero value otherwise.

### GetSuppressionQueryOk

`func (o *SecurityMonitoringSuppressionAttributes) GetSuppressionQueryOk() (*string, bool)`

GetSuppressionQueryOk returns a tuple with the SuppressionQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressionQuery

`func (o *SecurityMonitoringSuppressionAttributes) SetSuppressionQuery(v string)`

SetSuppressionQuery sets SuppressionQuery field to given value.

### HasSuppressionQuery

`func (o *SecurityMonitoringSuppressionAttributes) HasSuppressionQuery() bool`

HasSuppressionQuery returns a boolean if a field has been set.

### GetUpdateDate

`func (o *SecurityMonitoringSuppressionAttributes) GetUpdateDate() int64`

GetUpdateDate returns the UpdateDate field if non-nil, zero value otherwise.

### GetUpdateDateOk

`func (o *SecurityMonitoringSuppressionAttributes) GetUpdateDateOk() (*int64, bool)`

GetUpdateDateOk returns a tuple with the UpdateDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateDate

`func (o *SecurityMonitoringSuppressionAttributes) SetUpdateDate(v int64)`

SetUpdateDate sets UpdateDate field to given value.

### HasUpdateDate

`func (o *SecurityMonitoringSuppressionAttributes) HasUpdateDate() bool`

HasUpdateDate returns a boolean if a field has been set.

### GetUpdater

`func (o *SecurityMonitoringSuppressionAttributes) GetUpdater() SecurityMonitoringUser`

GetUpdater returns the Updater field if non-nil, zero value otherwise.

### GetUpdaterOk

`func (o *SecurityMonitoringSuppressionAttributes) GetUpdaterOk() (*SecurityMonitoringUser, bool)`

GetUpdaterOk returns a tuple with the Updater field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdater

`func (o *SecurityMonitoringSuppressionAttributes) SetUpdater(v SecurityMonitoringUser)`

SetUpdater sets Updater field to given value.

### HasUpdater

`func (o *SecurityMonitoringSuppressionAttributes) HasUpdater() bool`

HasUpdater returns a boolean if a field has been set.

### GetVersion

`func (o *SecurityMonitoringSuppressionAttributes) GetVersion() int32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SecurityMonitoringSuppressionAttributes) GetVersionOk() (*int32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SecurityMonitoringSuppressionAttributes) SetVersion(v int32)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SecurityMonitoringSuppressionAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


