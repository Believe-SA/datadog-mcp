# RoutingRuleAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Actions** | Pointer to [**[]RoutingRuleAction**](RoutingRuleAction.md) | Specifies the list of actions to perform when the routing rule matches. | [optional] 
**Query** | Pointer to **string** | Defines the query or condition that triggers this routing rule. | [optional] 
**TimeRestriction** | Pointer to [**TimeRestrictions**](TimeRestrictions.md) |  | [optional] 
**Urgency** | Pointer to [**Urgency**](Urgency.md) |  | [optional] 

## Methods

### NewRoutingRuleAttributes

`func NewRoutingRuleAttributes() *RoutingRuleAttributes`

NewRoutingRuleAttributes instantiates a new RoutingRuleAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRoutingRuleAttributesWithDefaults

`func NewRoutingRuleAttributesWithDefaults() *RoutingRuleAttributes`

NewRoutingRuleAttributesWithDefaults instantiates a new RoutingRuleAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActions

`func (o *RoutingRuleAttributes) GetActions() []RoutingRuleAction`

GetActions returns the Actions field if non-nil, zero value otherwise.

### GetActionsOk

`func (o *RoutingRuleAttributes) GetActionsOk() (*[]RoutingRuleAction, bool)`

GetActionsOk returns a tuple with the Actions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActions

`func (o *RoutingRuleAttributes) SetActions(v []RoutingRuleAction)`

SetActions sets Actions field to given value.

### HasActions

`func (o *RoutingRuleAttributes) HasActions() bool`

HasActions returns a boolean if a field has been set.

### GetQuery

`func (o *RoutingRuleAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *RoutingRuleAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *RoutingRuleAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *RoutingRuleAttributes) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetTimeRestriction

`func (o *RoutingRuleAttributes) GetTimeRestriction() TimeRestrictions`

GetTimeRestriction returns the TimeRestriction field if non-nil, zero value otherwise.

### GetTimeRestrictionOk

`func (o *RoutingRuleAttributes) GetTimeRestrictionOk() (*TimeRestrictions, bool)`

GetTimeRestrictionOk returns a tuple with the TimeRestriction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeRestriction

`func (o *RoutingRuleAttributes) SetTimeRestriction(v TimeRestrictions)`

SetTimeRestriction sets TimeRestriction field to given value.

### HasTimeRestriction

`func (o *RoutingRuleAttributes) HasTimeRestriction() bool`

HasTimeRestriction returns a boolean if a field has been set.

### GetUrgency

`func (o *RoutingRuleAttributes) GetUrgency() Urgency`

GetUrgency returns the Urgency field if non-nil, zero value otherwise.

### GetUrgencyOk

`func (o *RoutingRuleAttributes) GetUrgencyOk() (*Urgency, bool)`

GetUrgencyOk returns a tuple with the Urgency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrgency

`func (o *RoutingRuleAttributes) SetUrgency(v Urgency)`

SetUrgency sets Urgency field to given value.

### HasUrgency

`func (o *RoutingRuleAttributes) HasUrgency() bool`

HasUrgency returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


