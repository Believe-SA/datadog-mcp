# CustomCostsFileMetadataWithContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BilledCost** | Pointer to **float64** | Total cost in the cost file. | [optional] 
**BillingCurrency** | Pointer to **string** | Currency used in the Custom Costs file. | [optional] 
**ChargePeriod** | Pointer to [**CustomCostsFileUsageChargePeriod**](CustomCostsFileUsageChargePeriod.md) |  | [optional] 
**Content** | Pointer to [**[]CustomCostsFileLineItem**](CustomCostsFileLineItem.md) | Detail of the line items from the Custom Costs file. | [optional] 
**Name** | Pointer to **string** | Name of the Custom Costs file. | [optional] 
**ProviderNames** | Pointer to **[]string** | Providers contained in the Custom Costs file. | [optional] 
**Status** | Pointer to **string** | Status of the Custom Costs file. | [optional] 
**UploadedAt** | Pointer to **float64** | Timestamp in millisecond of the upload time of the Custom Costs file. | [optional] 
**UploadedBy** | Pointer to [**CustomCostsUser**](CustomCostsUser.md) |  | [optional] 

## Methods

### NewCustomCostsFileMetadataWithContent

`func NewCustomCostsFileMetadataWithContent() *CustomCostsFileMetadataWithContent`

NewCustomCostsFileMetadataWithContent instantiates a new CustomCostsFileMetadataWithContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomCostsFileMetadataWithContentWithDefaults

`func NewCustomCostsFileMetadataWithContentWithDefaults() *CustomCostsFileMetadataWithContent`

NewCustomCostsFileMetadataWithContentWithDefaults instantiates a new CustomCostsFileMetadataWithContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBilledCost

`func (o *CustomCostsFileMetadataWithContent) GetBilledCost() float64`

GetBilledCost returns the BilledCost field if non-nil, zero value otherwise.

### GetBilledCostOk

`func (o *CustomCostsFileMetadataWithContent) GetBilledCostOk() (*float64, bool)`

GetBilledCostOk returns a tuple with the BilledCost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBilledCost

`func (o *CustomCostsFileMetadataWithContent) SetBilledCost(v float64)`

SetBilledCost sets BilledCost field to given value.

### HasBilledCost

`func (o *CustomCostsFileMetadataWithContent) HasBilledCost() bool`

HasBilledCost returns a boolean if a field has been set.

### GetBillingCurrency

`func (o *CustomCostsFileMetadataWithContent) GetBillingCurrency() string`

GetBillingCurrency returns the BillingCurrency field if non-nil, zero value otherwise.

### GetBillingCurrencyOk

`func (o *CustomCostsFileMetadataWithContent) GetBillingCurrencyOk() (*string, bool)`

GetBillingCurrencyOk returns a tuple with the BillingCurrency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingCurrency

`func (o *CustomCostsFileMetadataWithContent) SetBillingCurrency(v string)`

SetBillingCurrency sets BillingCurrency field to given value.

### HasBillingCurrency

`func (o *CustomCostsFileMetadataWithContent) HasBillingCurrency() bool`

HasBillingCurrency returns a boolean if a field has been set.

### GetChargePeriod

`func (o *CustomCostsFileMetadataWithContent) GetChargePeriod() CustomCostsFileUsageChargePeriod`

GetChargePeriod returns the ChargePeriod field if non-nil, zero value otherwise.

### GetChargePeriodOk

`func (o *CustomCostsFileMetadataWithContent) GetChargePeriodOk() (*CustomCostsFileUsageChargePeriod, bool)`

GetChargePeriodOk returns a tuple with the ChargePeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargePeriod

`func (o *CustomCostsFileMetadataWithContent) SetChargePeriod(v CustomCostsFileUsageChargePeriod)`

SetChargePeriod sets ChargePeriod field to given value.

### HasChargePeriod

`func (o *CustomCostsFileMetadataWithContent) HasChargePeriod() bool`

HasChargePeriod returns a boolean if a field has been set.

### GetContent

`func (o *CustomCostsFileMetadataWithContent) GetContent() []CustomCostsFileLineItem`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *CustomCostsFileMetadataWithContent) GetContentOk() (*[]CustomCostsFileLineItem, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *CustomCostsFileMetadataWithContent) SetContent(v []CustomCostsFileLineItem)`

SetContent sets Content field to given value.

### HasContent

`func (o *CustomCostsFileMetadataWithContent) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetName

`func (o *CustomCostsFileMetadataWithContent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CustomCostsFileMetadataWithContent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CustomCostsFileMetadataWithContent) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CustomCostsFileMetadataWithContent) HasName() bool`

HasName returns a boolean if a field has been set.

### GetProviderNames

`func (o *CustomCostsFileMetadataWithContent) GetProviderNames() []string`

GetProviderNames returns the ProviderNames field if non-nil, zero value otherwise.

### GetProviderNamesOk

`func (o *CustomCostsFileMetadataWithContent) GetProviderNamesOk() (*[]string, bool)`

GetProviderNamesOk returns a tuple with the ProviderNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderNames

`func (o *CustomCostsFileMetadataWithContent) SetProviderNames(v []string)`

SetProviderNames sets ProviderNames field to given value.

### HasProviderNames

`func (o *CustomCostsFileMetadataWithContent) HasProviderNames() bool`

HasProviderNames returns a boolean if a field has been set.

### GetStatus

`func (o *CustomCostsFileMetadataWithContent) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CustomCostsFileMetadataWithContent) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CustomCostsFileMetadataWithContent) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CustomCostsFileMetadataWithContent) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUploadedAt

`func (o *CustomCostsFileMetadataWithContent) GetUploadedAt() float64`

GetUploadedAt returns the UploadedAt field if non-nil, zero value otherwise.

### GetUploadedAtOk

`func (o *CustomCostsFileMetadataWithContent) GetUploadedAtOk() (*float64, bool)`

GetUploadedAtOk returns a tuple with the UploadedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadedAt

`func (o *CustomCostsFileMetadataWithContent) SetUploadedAt(v float64)`

SetUploadedAt sets UploadedAt field to given value.

### HasUploadedAt

`func (o *CustomCostsFileMetadataWithContent) HasUploadedAt() bool`

HasUploadedAt returns a boolean if a field has been set.

### GetUploadedBy

`func (o *CustomCostsFileMetadataWithContent) GetUploadedBy() CustomCostsUser`

GetUploadedBy returns the UploadedBy field if non-nil, zero value otherwise.

### GetUploadedByOk

`func (o *CustomCostsFileMetadataWithContent) GetUploadedByOk() (*CustomCostsUser, bool)`

GetUploadedByOk returns a tuple with the UploadedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadedBy

`func (o *CustomCostsFileMetadataWithContent) SetUploadedBy(v CustomCostsUser)`

SetUploadedBy sets UploadedBy field to given value.

### HasUploadedBy

`func (o *CustomCostsFileMetadataWithContent) HasUploadedBy() bool`

HasUploadedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


