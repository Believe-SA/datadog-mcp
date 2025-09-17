# CreateRuleRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RuleAttributes**](RuleAttributes.md) |  | [optional] 
**Type** | Pointer to [**RuleType**](RuleType.md) |  | [optional] [default to RULE]

## Methods

### NewCreateRuleRequestData

`func NewCreateRuleRequestData() *CreateRuleRequestData`

NewCreateRuleRequestData instantiates a new CreateRuleRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateRuleRequestDataWithDefaults

`func NewCreateRuleRequestDataWithDefaults() *CreateRuleRequestData`

NewCreateRuleRequestDataWithDefaults instantiates a new CreateRuleRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CreateRuleRequestData) GetAttributes() RuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CreateRuleRequestData) GetAttributesOk() (*RuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CreateRuleRequestData) SetAttributes(v RuleAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CreateRuleRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *CreateRuleRequestData) GetType() RuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreateRuleRequestData) GetTypeOk() (*RuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreateRuleRequestData) SetType(v RuleType)`

SetType sets Type field to given value.

### HasType

`func (o *CreateRuleRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


