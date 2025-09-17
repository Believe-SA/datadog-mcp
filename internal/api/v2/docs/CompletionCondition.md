# CompletionCondition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Operand1** | **interface{}** | The &#x60;CompletionCondition&#x60; &#x60;operand1&#x60;. | 
**Operand2** | Pointer to **interface{}** | The &#x60;CompletionCondition&#x60; &#x60;operand2&#x60;. | [optional] 
**Operator** | [**CompletionConditionOperator**](CompletionConditionOperator.md) |  | 

## Methods

### NewCompletionCondition

`func NewCompletionCondition(operand1 interface{}, operator CompletionConditionOperator, ) *CompletionCondition`

NewCompletionCondition instantiates a new CompletionCondition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompletionConditionWithDefaults

`func NewCompletionConditionWithDefaults() *CompletionCondition`

NewCompletionConditionWithDefaults instantiates a new CompletionCondition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOperand1

`func (o *CompletionCondition) GetOperand1() interface{}`

GetOperand1 returns the Operand1 field if non-nil, zero value otherwise.

### GetOperand1Ok

`func (o *CompletionCondition) GetOperand1Ok() (*interface{}, bool)`

GetOperand1Ok returns a tuple with the Operand1 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperand1

`func (o *CompletionCondition) SetOperand1(v interface{})`

SetOperand1 sets Operand1 field to given value.


### SetOperand1Nil

`func (o *CompletionCondition) SetOperand1Nil(b bool)`

 SetOperand1Nil sets the value for Operand1 to be an explicit nil

### UnsetOperand1
`func (o *CompletionCondition) UnsetOperand1()`

UnsetOperand1 ensures that no value is present for Operand1, not even an explicit nil
### GetOperand2

`func (o *CompletionCondition) GetOperand2() interface{}`

GetOperand2 returns the Operand2 field if non-nil, zero value otherwise.

### GetOperand2Ok

`func (o *CompletionCondition) GetOperand2Ok() (*interface{}, bool)`

GetOperand2Ok returns a tuple with the Operand2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperand2

`func (o *CompletionCondition) SetOperand2(v interface{})`

SetOperand2 sets Operand2 field to given value.

### HasOperand2

`func (o *CompletionCondition) HasOperand2() bool`

HasOperand2 returns a boolean if a field has been set.

### SetOperand2Nil

`func (o *CompletionCondition) SetOperand2Nil(b bool)`

 SetOperand2Nil sets the value for Operand2 to be an explicit nil

### UnsetOperand2
`func (o *CompletionCondition) UnsetOperand2()`

UnsetOperand2 ensures that no value is present for Operand2, not even an explicit nil
### GetOperator

`func (o *CompletionCondition) GetOperator() CompletionConditionOperator`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *CompletionCondition) GetOperatorOk() (*CompletionConditionOperator, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *CompletionCondition) SetOperator(v CompletionConditionOperator)`

SetOperator sets Operator field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


