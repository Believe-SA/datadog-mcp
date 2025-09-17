# ChargebackBreakdown

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChargeType** | Pointer to **string** | The type of charge for a particular product. | [optional] 
**Cost** | Pointer to **float64** | The cost for a particular product and charge type during a given month. | [optional] 
**ProductName** | Pointer to **string** | The product for which cost is being reported. | [optional] 

## Methods

### NewChargebackBreakdown

`func NewChargebackBreakdown() *ChargebackBreakdown`

NewChargebackBreakdown instantiates a new ChargebackBreakdown object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChargebackBreakdownWithDefaults

`func NewChargebackBreakdownWithDefaults() *ChargebackBreakdown`

NewChargebackBreakdownWithDefaults instantiates a new ChargebackBreakdown object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChargeType

`func (o *ChargebackBreakdown) GetChargeType() string`

GetChargeType returns the ChargeType field if non-nil, zero value otherwise.

### GetChargeTypeOk

`func (o *ChargebackBreakdown) GetChargeTypeOk() (*string, bool)`

GetChargeTypeOk returns a tuple with the ChargeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargeType

`func (o *ChargebackBreakdown) SetChargeType(v string)`

SetChargeType sets ChargeType field to given value.

### HasChargeType

`func (o *ChargebackBreakdown) HasChargeType() bool`

HasChargeType returns a boolean if a field has been set.

### GetCost

`func (o *ChargebackBreakdown) GetCost() float64`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *ChargebackBreakdown) GetCostOk() (*float64, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *ChargebackBreakdown) SetCost(v float64)`

SetCost sets Cost field to given value.

### HasCost

`func (o *ChargebackBreakdown) HasCost() bool`

HasCost returns a boolean if a field has been set.

### GetProductName

`func (o *ChargebackBreakdown) GetProductName() string`

GetProductName returns the ProductName field if non-nil, zero value otherwise.

### GetProductNameOk

`func (o *ChargebackBreakdown) GetProductNameOk() (*string, bool)`

GetProductNameOk returns a tuple with the ProductName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductName

`func (o *ChargebackBreakdown) SetProductName(v string)`

SetProductName sets ProductName field to given value.

### HasProductName

`func (o *ChargebackBreakdown) HasProductName() bool`

HasProductName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


