# CustomCostsFileMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BilledCost** | Pointer to **float64** | Total cost in the cost file. | [optional] 
**BillingCurrency** | Pointer to **string** | Currency used in the Custom Costs file. | [optional] 
**ChargePeriod** | Pointer to [**CustomCostsFileUsageChargePeriod**](CustomCostsFileUsageChargePeriod.md) |  | [optional] 
**Name** | Pointer to **string** | Name of the Custom Costs file. | [optional] 
**ProviderNames** | Pointer to **[]string** | Providers contained in the Custom Costs file. | [optional] 
**Status** | Pointer to **string** | Status of the Custom Costs file. | [optional] 
**UploadedAt** | Pointer to **float64** | Timestamp, in millisecond, of the upload time of the Custom Costs file. | [optional] 
**UploadedBy** | Pointer to [**CustomCostsUser**](CustomCostsUser.md) |  | [optional] 

## Methods

### NewCustomCostsFileMetadata

`func NewCustomCostsFileMetadata() *CustomCostsFileMetadata`

NewCustomCostsFileMetadata instantiates a new CustomCostsFileMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomCostsFileMetadataWithDefaults

`func NewCustomCostsFileMetadataWithDefaults() *CustomCostsFileMetadata`

NewCustomCostsFileMetadataWithDefaults instantiates a new CustomCostsFileMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBilledCost

`func (o *CustomCostsFileMetadata) GetBilledCost() float64`

GetBilledCost returns the BilledCost field if non-nil, zero value otherwise.

### GetBilledCostOk

`func (o *CustomCostsFileMetadata) GetBilledCostOk() (*float64, bool)`

GetBilledCostOk returns a tuple with the BilledCost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBilledCost

`func (o *CustomCostsFileMetadata) SetBilledCost(v float64)`

SetBilledCost sets BilledCost field to given value.

### HasBilledCost

`func (o *CustomCostsFileMetadata) HasBilledCost() bool`

HasBilledCost returns a boolean if a field has been set.

### GetBillingCurrency

`func (o *CustomCostsFileMetadata) GetBillingCurrency() string`

GetBillingCurrency returns the BillingCurrency field if non-nil, zero value otherwise.

### GetBillingCurrencyOk

`func (o *CustomCostsFileMetadata) GetBillingCurrencyOk() (*string, bool)`

GetBillingCurrencyOk returns a tuple with the BillingCurrency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingCurrency

`func (o *CustomCostsFileMetadata) SetBillingCurrency(v string)`

SetBillingCurrency sets BillingCurrency field to given value.

### HasBillingCurrency

`func (o *CustomCostsFileMetadata) HasBillingCurrency() bool`

HasBillingCurrency returns a boolean if a field has been set.

### GetChargePeriod

`func (o *CustomCostsFileMetadata) GetChargePeriod() CustomCostsFileUsageChargePeriod`

GetChargePeriod returns the ChargePeriod field if non-nil, zero value otherwise.

### GetChargePeriodOk

`func (o *CustomCostsFileMetadata) GetChargePeriodOk() (*CustomCostsFileUsageChargePeriod, bool)`

GetChargePeriodOk returns a tuple with the ChargePeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargePeriod

`func (o *CustomCostsFileMetadata) SetChargePeriod(v CustomCostsFileUsageChargePeriod)`

SetChargePeriod sets ChargePeriod field to given value.

### HasChargePeriod

`func (o *CustomCostsFileMetadata) HasChargePeriod() bool`

HasChargePeriod returns a boolean if a field has been set.

### GetName

`func (o *CustomCostsFileMetadata) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CustomCostsFileMetadata) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CustomCostsFileMetadata) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CustomCostsFileMetadata) HasName() bool`

HasName returns a boolean if a field has been set.

### GetProviderNames

`func (o *CustomCostsFileMetadata) GetProviderNames() []string`

GetProviderNames returns the ProviderNames field if non-nil, zero value otherwise.

### GetProviderNamesOk

`func (o *CustomCostsFileMetadata) GetProviderNamesOk() (*[]string, bool)`

GetProviderNamesOk returns a tuple with the ProviderNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderNames

`func (o *CustomCostsFileMetadata) SetProviderNames(v []string)`

SetProviderNames sets ProviderNames field to given value.

### HasProviderNames

`func (o *CustomCostsFileMetadata) HasProviderNames() bool`

HasProviderNames returns a boolean if a field has been set.

### GetStatus

`func (o *CustomCostsFileMetadata) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CustomCostsFileMetadata) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CustomCostsFileMetadata) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CustomCostsFileMetadata) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUploadedAt

`func (o *CustomCostsFileMetadata) GetUploadedAt() float64`

GetUploadedAt returns the UploadedAt field if non-nil, zero value otherwise.

### GetUploadedAtOk

`func (o *CustomCostsFileMetadata) GetUploadedAtOk() (*float64, bool)`

GetUploadedAtOk returns a tuple with the UploadedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadedAt

`func (o *CustomCostsFileMetadata) SetUploadedAt(v float64)`

SetUploadedAt sets UploadedAt field to given value.

### HasUploadedAt

`func (o *CustomCostsFileMetadata) HasUploadedAt() bool`

HasUploadedAt returns a boolean if a field has been set.

### GetUploadedBy

`func (o *CustomCostsFileMetadata) GetUploadedBy() CustomCostsUser`

GetUploadedBy returns the UploadedBy field if non-nil, zero value otherwise.

### GetUploadedByOk

`func (o *CustomCostsFileMetadata) GetUploadedByOk() (*CustomCostsUser, bool)`

GetUploadedByOk returns a tuple with the UploadedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadedBy

`func (o *CustomCostsFileMetadata) SetUploadedBy(v CustomCostsUser)`

SetUploadedBy sets UploadedBy field to given value.

### HasUploadedBy

`func (o *CustomCostsFileMetadata) HasUploadedBy() bool`

HasUploadedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


