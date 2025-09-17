# UpdateRuleRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RuleAttributes**](RuleAttributes.md) |  | [optional] 
**Type** | Pointer to [**RuleType**](RuleType.md) |  | [optional] [default to RULE]

## Methods

### NewUpdateRuleRequestData

`func NewUpdateRuleRequestData() *UpdateRuleRequestData`

NewUpdateRuleRequestData instantiates a new UpdateRuleRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateRuleRequestDataWithDefaults

`func NewUpdateRuleRequestDataWithDefaults() *UpdateRuleRequestData`

NewUpdateRuleRequestDataWithDefaults instantiates a new UpdateRuleRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UpdateRuleRequestData) GetAttributes() RuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UpdateRuleRequestData) GetAttributesOk() (*RuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UpdateRuleRequestData) SetAttributes(v RuleAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UpdateRuleRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *UpdateRuleRequestData) GetType() RuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UpdateRuleRequestData) GetTypeOk() (*RuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UpdateRuleRequestData) SetType(v RuleType)`

SetType sets Type field to given value.

### HasType

`func (o *UpdateRuleRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


