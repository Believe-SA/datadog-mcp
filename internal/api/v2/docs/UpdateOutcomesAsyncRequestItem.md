# UpdateOutcomesAsyncRequestItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EntityReference** | **string** | The unique reference for an IDP entity. | 
**Remarks** | Pointer to **string** | Any remarks regarding the scorecard rule&#39;s evaluation. Supports HTML hyperlinks. | [optional] 
**RuleId** | **string** | The unique ID for a scorecard rule. | 
**State** | [**State**](State.md) |  | 

## Methods

### NewUpdateOutcomesAsyncRequestItem

`func NewUpdateOutcomesAsyncRequestItem(entityReference string, ruleId string, state State, ) *UpdateOutcomesAsyncRequestItem`

NewUpdateOutcomesAsyncRequestItem instantiates a new UpdateOutcomesAsyncRequestItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateOutcomesAsyncRequestItemWithDefaults

`func NewUpdateOutcomesAsyncRequestItemWithDefaults() *UpdateOutcomesAsyncRequestItem`

NewUpdateOutcomesAsyncRequestItemWithDefaults instantiates a new UpdateOutcomesAsyncRequestItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEntityReference

`func (o *UpdateOutcomesAsyncRequestItem) GetEntityReference() string`

GetEntityReference returns the EntityReference field if non-nil, zero value otherwise.

### GetEntityReferenceOk

`func (o *UpdateOutcomesAsyncRequestItem) GetEntityReferenceOk() (*string, bool)`

GetEntityReferenceOk returns a tuple with the EntityReference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntityReference

`func (o *UpdateOutcomesAsyncRequestItem) SetEntityReference(v string)`

SetEntityReference sets EntityReference field to given value.


### GetRemarks

`func (o *UpdateOutcomesAsyncRequestItem) GetRemarks() string`

GetRemarks returns the Remarks field if non-nil, zero value otherwise.

### GetRemarksOk

`func (o *UpdateOutcomesAsyncRequestItem) GetRemarksOk() (*string, bool)`

GetRemarksOk returns a tuple with the Remarks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemarks

`func (o *UpdateOutcomesAsyncRequestItem) SetRemarks(v string)`

SetRemarks sets Remarks field to given value.

### HasRemarks

`func (o *UpdateOutcomesAsyncRequestItem) HasRemarks() bool`

HasRemarks returns a boolean if a field has been set.

### GetRuleId

`func (o *UpdateOutcomesAsyncRequestItem) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *UpdateOutcomesAsyncRequestItem) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *UpdateOutcomesAsyncRequestItem) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.


### GetState

`func (o *UpdateOutcomesAsyncRequestItem) GetState() State`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *UpdateOutcomesAsyncRequestItem) GetStateOk() (*State, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *UpdateOutcomesAsyncRequestItem) SetState(v State)`

SetState sets State field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


