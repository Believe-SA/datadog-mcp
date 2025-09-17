# OutcomesBatchRequestItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Remarks** | Pointer to **string** | Any remarks regarding the scorecard rule&#39;s evaluation, and supports HTML hyperlinks. | [optional] 
**RuleId** | **string** | The unique ID for a scorecard rule. | 
**ServiceName** | **string** | The unique name for a service in the catalog. | 
**State** | [**State**](State.md) |  | 

## Methods

### NewOutcomesBatchRequestItem

`func NewOutcomesBatchRequestItem(ruleId string, serviceName string, state State, ) *OutcomesBatchRequestItem`

NewOutcomesBatchRequestItem instantiates a new OutcomesBatchRequestItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOutcomesBatchRequestItemWithDefaults

`func NewOutcomesBatchRequestItemWithDefaults() *OutcomesBatchRequestItem`

NewOutcomesBatchRequestItemWithDefaults instantiates a new OutcomesBatchRequestItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRemarks

`func (o *OutcomesBatchRequestItem) GetRemarks() string`

GetRemarks returns the Remarks field if non-nil, zero value otherwise.

### GetRemarksOk

`func (o *OutcomesBatchRequestItem) GetRemarksOk() (*string, bool)`

GetRemarksOk returns a tuple with the Remarks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemarks

`func (o *OutcomesBatchRequestItem) SetRemarks(v string)`

SetRemarks sets Remarks field to given value.

### HasRemarks

`func (o *OutcomesBatchRequestItem) HasRemarks() bool`

HasRemarks returns a boolean if a field has been set.

### GetRuleId

`func (o *OutcomesBatchRequestItem) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *OutcomesBatchRequestItem) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *OutcomesBatchRequestItem) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.


### GetServiceName

`func (o *OutcomesBatchRequestItem) GetServiceName() string`

GetServiceName returns the ServiceName field if non-nil, zero value otherwise.

### GetServiceNameOk

`func (o *OutcomesBatchRequestItem) GetServiceNameOk() (*string, bool)`

GetServiceNameOk returns a tuple with the ServiceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceName

`func (o *OutcomesBatchRequestItem) SetServiceName(v string)`

SetServiceName sets ServiceName field to given value.


### GetState

`func (o *OutcomesBatchRequestItem) GetState() State`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OutcomesBatchRequestItem) GetStateOk() (*State, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OutcomesBatchRequestItem) SetState(v State)`

SetState sets State field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


