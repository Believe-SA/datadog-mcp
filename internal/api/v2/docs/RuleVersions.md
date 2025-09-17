# RuleVersions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Changes** | Pointer to [**[]RuleVersionUpdate**](RuleVersionUpdate.md) | A list of changes. | [optional] 
**Rule** | Pointer to [**SecurityMonitoringRuleResponse**](SecurityMonitoringRuleResponse.md) |  | [optional] 

## Methods

### NewRuleVersions

`func NewRuleVersions() *RuleVersions`

NewRuleVersions instantiates a new RuleVersions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleVersionsWithDefaults

`func NewRuleVersionsWithDefaults() *RuleVersions`

NewRuleVersionsWithDefaults instantiates a new RuleVersions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChanges

`func (o *RuleVersions) GetChanges() []RuleVersionUpdate`

GetChanges returns the Changes field if non-nil, zero value otherwise.

### GetChangesOk

`func (o *RuleVersions) GetChangesOk() (*[]RuleVersionUpdate, bool)`

GetChangesOk returns a tuple with the Changes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChanges

`func (o *RuleVersions) SetChanges(v []RuleVersionUpdate)`

SetChanges sets Changes field to given value.

### HasChanges

`func (o *RuleVersions) HasChanges() bool`

HasChanges returns a boolean if a field has been set.

### GetRule

`func (o *RuleVersions) GetRule() SecurityMonitoringRuleResponse`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *RuleVersions) GetRuleOk() (*SecurityMonitoringRuleResponse, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *RuleVersions) SetRule(v SecurityMonitoringRuleResponse)`

SetRule sets Rule field to given value.

### HasRule

`func (o *RuleVersions) HasRule() bool`

HasRule returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


