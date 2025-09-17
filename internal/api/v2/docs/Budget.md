# Budget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**BudgetAttributes**](BudgetAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The id of the budget. | [optional] 
**Type** | Pointer to **string** | The type of the object, must be &#x60;budget&#x60;. | [optional] 

## Methods

### NewBudget

`func NewBudget() *Budget`

NewBudget instantiates a new Budget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBudgetWithDefaults

`func NewBudgetWithDefaults() *Budget`

NewBudgetWithDefaults instantiates a new Budget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Budget) GetAttributes() BudgetAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Budget) GetAttributesOk() (*BudgetAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Budget) SetAttributes(v BudgetAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *Budget) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *Budget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Budget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Budget) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Budget) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *Budget) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Budget) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Budget) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Budget) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


