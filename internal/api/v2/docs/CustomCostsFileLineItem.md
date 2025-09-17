# CustomCostsFileLineItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BilledCost** | Pointer to **float64** | Total cost in the cost file. | [optional] 
**BillingCurrency** | Pointer to **string** | Currency used in the Custom Costs file. | [optional] 
**ChargeDescription** | Pointer to **string** | Description for the line item cost. | [optional] 
**ChargePeriodEnd** | Pointer to **string** | End date of the usage charge. | [optional] 
**ChargePeriodStart** | Pointer to **string** | Start date of the usage charge. | [optional] 
**ProviderName** | Pointer to **string** | Name of the provider for the line item. | [optional] 
**Tags** | Pointer to **map[string]string** | Additional tags for the line item. | [optional] 

## Methods

### NewCustomCostsFileLineItem

`func NewCustomCostsFileLineItem() *CustomCostsFileLineItem`

NewCustomCostsFileLineItem instantiates a new CustomCostsFileLineItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomCostsFileLineItemWithDefaults

`func NewCustomCostsFileLineItemWithDefaults() *CustomCostsFileLineItem`

NewCustomCostsFileLineItemWithDefaults instantiates a new CustomCostsFileLineItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBilledCost

`func (o *CustomCostsFileLineItem) GetBilledCost() float64`

GetBilledCost returns the BilledCost field if non-nil, zero value otherwise.

### GetBilledCostOk

`func (o *CustomCostsFileLineItem) GetBilledCostOk() (*float64, bool)`

GetBilledCostOk returns a tuple with the BilledCost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBilledCost

`func (o *CustomCostsFileLineItem) SetBilledCost(v float64)`

SetBilledCost sets BilledCost field to given value.

### HasBilledCost

`func (o *CustomCostsFileLineItem) HasBilledCost() bool`

HasBilledCost returns a boolean if a field has been set.

### GetBillingCurrency

`func (o *CustomCostsFileLineItem) GetBillingCurrency() string`

GetBillingCurrency returns the BillingCurrency field if non-nil, zero value otherwise.

### GetBillingCurrencyOk

`func (o *CustomCostsFileLineItem) GetBillingCurrencyOk() (*string, bool)`

GetBillingCurrencyOk returns a tuple with the BillingCurrency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingCurrency

`func (o *CustomCostsFileLineItem) SetBillingCurrency(v string)`

SetBillingCurrency sets BillingCurrency field to given value.

### HasBillingCurrency

`func (o *CustomCostsFileLineItem) HasBillingCurrency() bool`

HasBillingCurrency returns a boolean if a field has been set.

### GetChargeDescription

`func (o *CustomCostsFileLineItem) GetChargeDescription() string`

GetChargeDescription returns the ChargeDescription field if non-nil, zero value otherwise.

### GetChargeDescriptionOk

`func (o *CustomCostsFileLineItem) GetChargeDescriptionOk() (*string, bool)`

GetChargeDescriptionOk returns a tuple with the ChargeDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargeDescription

`func (o *CustomCostsFileLineItem) SetChargeDescription(v string)`

SetChargeDescription sets ChargeDescription field to given value.

### HasChargeDescription

`func (o *CustomCostsFileLineItem) HasChargeDescription() bool`

HasChargeDescription returns a boolean if a field has been set.

### GetChargePeriodEnd

`func (o *CustomCostsFileLineItem) GetChargePeriodEnd() string`

GetChargePeriodEnd returns the ChargePeriodEnd field if non-nil, zero value otherwise.

### GetChargePeriodEndOk

`func (o *CustomCostsFileLineItem) GetChargePeriodEndOk() (*string, bool)`

GetChargePeriodEndOk returns a tuple with the ChargePeriodEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargePeriodEnd

`func (o *CustomCostsFileLineItem) SetChargePeriodEnd(v string)`

SetChargePeriodEnd sets ChargePeriodEnd field to given value.

### HasChargePeriodEnd

`func (o *CustomCostsFileLineItem) HasChargePeriodEnd() bool`

HasChargePeriodEnd returns a boolean if a field has been set.

### GetChargePeriodStart

`func (o *CustomCostsFileLineItem) GetChargePeriodStart() string`

GetChargePeriodStart returns the ChargePeriodStart field if non-nil, zero value otherwise.

### GetChargePeriodStartOk

`func (o *CustomCostsFileLineItem) GetChargePeriodStartOk() (*string, bool)`

GetChargePeriodStartOk returns a tuple with the ChargePeriodStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargePeriodStart

`func (o *CustomCostsFileLineItem) SetChargePeriodStart(v string)`

SetChargePeriodStart sets ChargePeriodStart field to given value.

### HasChargePeriodStart

`func (o *CustomCostsFileLineItem) HasChargePeriodStart() bool`

HasChargePeriodStart returns a boolean if a field has been set.

### GetProviderName

`func (o *CustomCostsFileLineItem) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *CustomCostsFileLineItem) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *CustomCostsFileLineItem) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *CustomCostsFileLineItem) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.

### GetTags

`func (o *CustomCostsFileLineItem) GetTags() map[string]string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CustomCostsFileLineItem) GetTagsOk() (*map[string]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CustomCostsFileLineItem) SetTags(v map[string]string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CustomCostsFileLineItem) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


