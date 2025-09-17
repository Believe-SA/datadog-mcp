# RuleVersionHistory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | Pointer to **int32** | The number of rule versions. | [optional] 
**Data** | Pointer to [**map[string]RuleVersions**](RuleVersions.md) | The &#x60;RuleVersionHistory&#x60; &#x60;data&#x60;. | [optional] 

## Methods

### NewRuleVersionHistory

`func NewRuleVersionHistory() *RuleVersionHistory`

NewRuleVersionHistory instantiates a new RuleVersionHistory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleVersionHistoryWithDefaults

`func NewRuleVersionHistoryWithDefaults() *RuleVersionHistory`

NewRuleVersionHistoryWithDefaults instantiates a new RuleVersionHistory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *RuleVersionHistory) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *RuleVersionHistory) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *RuleVersionHistory) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *RuleVersionHistory) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetData

`func (o *RuleVersionHistory) GetData() map[string]RuleVersions`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *RuleVersionHistory) GetDataOk() (*map[string]RuleVersions, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *RuleVersionHistory) SetData(v map[string]RuleVersions)`

SetData sets Data field to given value.

### HasData

`func (o *RuleVersionHistory) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


