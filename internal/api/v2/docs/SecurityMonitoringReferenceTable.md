# SecurityMonitoringReferenceTable

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CheckPresence** | Pointer to **bool** | Whether to include or exclude the matched values. | [optional] 
**ColumnName** | Pointer to **string** | The name of the column in the reference table. | [optional] 
**LogFieldPath** | Pointer to **string** | The field in the log to match against the reference table. | [optional] 
**RuleQueryName** | Pointer to **string** | The name of the query to apply the reference table to. | [optional] 
**TableName** | Pointer to **string** | The name of the reference table. | [optional] 

## Methods

### NewSecurityMonitoringReferenceTable

`func NewSecurityMonitoringReferenceTable() *SecurityMonitoringReferenceTable`

NewSecurityMonitoringReferenceTable instantiates a new SecurityMonitoringReferenceTable object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringReferenceTableWithDefaults

`func NewSecurityMonitoringReferenceTableWithDefaults() *SecurityMonitoringReferenceTable`

NewSecurityMonitoringReferenceTableWithDefaults instantiates a new SecurityMonitoringReferenceTable object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCheckPresence

`func (o *SecurityMonitoringReferenceTable) GetCheckPresence() bool`

GetCheckPresence returns the CheckPresence field if non-nil, zero value otherwise.

### GetCheckPresenceOk

`func (o *SecurityMonitoringReferenceTable) GetCheckPresenceOk() (*bool, bool)`

GetCheckPresenceOk returns a tuple with the CheckPresence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckPresence

`func (o *SecurityMonitoringReferenceTable) SetCheckPresence(v bool)`

SetCheckPresence sets CheckPresence field to given value.

### HasCheckPresence

`func (o *SecurityMonitoringReferenceTable) HasCheckPresence() bool`

HasCheckPresence returns a boolean if a field has been set.

### GetColumnName

`func (o *SecurityMonitoringReferenceTable) GetColumnName() string`

GetColumnName returns the ColumnName field if non-nil, zero value otherwise.

### GetColumnNameOk

`func (o *SecurityMonitoringReferenceTable) GetColumnNameOk() (*string, bool)`

GetColumnNameOk returns a tuple with the ColumnName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumnName

`func (o *SecurityMonitoringReferenceTable) SetColumnName(v string)`

SetColumnName sets ColumnName field to given value.

### HasColumnName

`func (o *SecurityMonitoringReferenceTable) HasColumnName() bool`

HasColumnName returns a boolean if a field has been set.

### GetLogFieldPath

`func (o *SecurityMonitoringReferenceTable) GetLogFieldPath() string`

GetLogFieldPath returns the LogFieldPath field if non-nil, zero value otherwise.

### GetLogFieldPathOk

`func (o *SecurityMonitoringReferenceTable) GetLogFieldPathOk() (*string, bool)`

GetLogFieldPathOk returns a tuple with the LogFieldPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogFieldPath

`func (o *SecurityMonitoringReferenceTable) SetLogFieldPath(v string)`

SetLogFieldPath sets LogFieldPath field to given value.

### HasLogFieldPath

`func (o *SecurityMonitoringReferenceTable) HasLogFieldPath() bool`

HasLogFieldPath returns a boolean if a field has been set.

### GetRuleQueryName

`func (o *SecurityMonitoringReferenceTable) GetRuleQueryName() string`

GetRuleQueryName returns the RuleQueryName field if non-nil, zero value otherwise.

### GetRuleQueryNameOk

`func (o *SecurityMonitoringReferenceTable) GetRuleQueryNameOk() (*string, bool)`

GetRuleQueryNameOk returns a tuple with the RuleQueryName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleQueryName

`func (o *SecurityMonitoringReferenceTable) SetRuleQueryName(v string)`

SetRuleQueryName sets RuleQueryName field to given value.

### HasRuleQueryName

`func (o *SecurityMonitoringReferenceTable) HasRuleQueryName() bool`

HasRuleQueryName returns a boolean if a field has been set.

### GetTableName

`func (o *SecurityMonitoringReferenceTable) GetTableName() string`

GetTableName returns the TableName field if non-nil, zero value otherwise.

### GetTableNameOk

`func (o *SecurityMonitoringReferenceTable) GetTableNameOk() (*string, bool)`

GetTableNameOk returns a tuple with the TableName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTableName

`func (o *SecurityMonitoringReferenceTable) SetTableName(v string)`

SetTableName sets TableName field to given value.

### HasTableName

`func (o *SecurityMonitoringReferenceTable) HasTableName() bool`

HasTableName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


