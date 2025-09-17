# Selectors

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | Pointer to **string** | The query is composed of one or several key:value pairs, which can be used to filter security issues on tags and attributes. | [optional] 
**RuleTypes** | Pointer to [**[]RuleTypesItems**](RuleTypesItems.md) | Security rule types used as filters in security rules. | [optional] 
**Severities** | Pointer to [**[]RuleSeverity**](RuleSeverity.md) | The security rules severities to consider. | [optional] 
**TriggerSource** | [**TriggerSource**](TriggerSource.md) |  | 

## Methods

### NewSelectors

`func NewSelectors(triggerSource TriggerSource, ) *Selectors`

NewSelectors instantiates a new Selectors object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSelectorsWithDefaults

`func NewSelectorsWithDefaults() *Selectors`

NewSelectorsWithDefaults instantiates a new Selectors object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *Selectors) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *Selectors) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *Selectors) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *Selectors) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetRuleTypes

`func (o *Selectors) GetRuleTypes() []RuleTypesItems`

GetRuleTypes returns the RuleTypes field if non-nil, zero value otherwise.

### GetRuleTypesOk

`func (o *Selectors) GetRuleTypesOk() (*[]RuleTypesItems, bool)`

GetRuleTypesOk returns a tuple with the RuleTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleTypes

`func (o *Selectors) SetRuleTypes(v []RuleTypesItems)`

SetRuleTypes sets RuleTypes field to given value.

### HasRuleTypes

`func (o *Selectors) HasRuleTypes() bool`

HasRuleTypes returns a boolean if a field has been set.

### GetSeverities

`func (o *Selectors) GetSeverities() []RuleSeverity`

GetSeverities returns the Severities field if non-nil, zero value otherwise.

### GetSeveritiesOk

`func (o *Selectors) GetSeveritiesOk() (*[]RuleSeverity, bool)`

GetSeveritiesOk returns a tuple with the Severities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverities

`func (o *Selectors) SetSeverities(v []RuleSeverity)`

SetSeverities sets Severities field to given value.

### HasSeverities

`func (o *Selectors) HasSeverities() bool`

HasSeverities returns a boolean if a field has been set.

### GetTriggerSource

`func (o *Selectors) GetTriggerSource() TriggerSource`

GetTriggerSource returns the TriggerSource field if non-nil, zero value otherwise.

### GetTriggerSourceOk

`func (o *Selectors) GetTriggerSourceOk() (*TriggerSource, bool)`

GetTriggerSourceOk returns a tuple with the TriggerSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerSource

`func (o *Selectors) SetTriggerSource(v TriggerSource)`

SetTriggerSource sets TriggerSource field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


