# ApplicationSecurityWafCustomRuleAction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | Pointer to [**ApplicationSecurityWafCustomRuleActionAction**](ApplicationSecurityWafCustomRuleActionAction.md) |  | [optional] [default to BLOCK_REQUEST]
**Parameters** | Pointer to [**ApplicationSecurityWafCustomRuleActionParameters**](ApplicationSecurityWafCustomRuleActionParameters.md) |  | [optional] 

## Methods

### NewApplicationSecurityWafCustomRuleAction

`func NewApplicationSecurityWafCustomRuleAction() *ApplicationSecurityWafCustomRuleAction`

NewApplicationSecurityWafCustomRuleAction instantiates a new ApplicationSecurityWafCustomRuleAction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleActionWithDefaults

`func NewApplicationSecurityWafCustomRuleActionWithDefaults() *ApplicationSecurityWafCustomRuleAction`

NewApplicationSecurityWafCustomRuleActionWithDefaults instantiates a new ApplicationSecurityWafCustomRuleAction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *ApplicationSecurityWafCustomRuleAction) GetAction() ApplicationSecurityWafCustomRuleActionAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *ApplicationSecurityWafCustomRuleAction) GetActionOk() (*ApplicationSecurityWafCustomRuleActionAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *ApplicationSecurityWafCustomRuleAction) SetAction(v ApplicationSecurityWafCustomRuleActionAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *ApplicationSecurityWafCustomRuleAction) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetParameters

`func (o *ApplicationSecurityWafCustomRuleAction) GetParameters() ApplicationSecurityWafCustomRuleActionParameters`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *ApplicationSecurityWafCustomRuleAction) GetParametersOk() (*ApplicationSecurityWafCustomRuleActionParameters, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *ApplicationSecurityWafCustomRuleAction) SetParameters(v ApplicationSecurityWafCustomRuleActionParameters)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *ApplicationSecurityWafCustomRuleAction) HasParameters() bool`

HasParameters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


