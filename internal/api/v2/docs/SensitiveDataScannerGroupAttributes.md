# SensitiveDataScannerGroupAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of the group. | [optional] 
**Filter** | Pointer to [**SensitiveDataScannerFilter**](SensitiveDataScannerFilter.md) |  | [optional] 
**IsEnabled** | Pointer to **bool** | Whether or not the group is enabled. | [optional] 
**Name** | Pointer to **string** | Name of the group. | [optional] 
**ProductList** | Pointer to [**[]SensitiveDataScannerProduct**](SensitiveDataScannerProduct.md) | List of products the scanning group applies. | [optional] 
**Samplings** | Pointer to [**[]SensitiveDataScannerSamplings**](SensitiveDataScannerSamplings.md) | List of sampling rates per product type. | [optional] 

## Methods

### NewSensitiveDataScannerGroupAttributes

`func NewSensitiveDataScannerGroupAttributes() *SensitiveDataScannerGroupAttributes`

NewSensitiveDataScannerGroupAttributes instantiates a new SensitiveDataScannerGroupAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGroupAttributesWithDefaults

`func NewSensitiveDataScannerGroupAttributesWithDefaults() *SensitiveDataScannerGroupAttributes`

NewSensitiveDataScannerGroupAttributesWithDefaults instantiates a new SensitiveDataScannerGroupAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *SensitiveDataScannerGroupAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SensitiveDataScannerGroupAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SensitiveDataScannerGroupAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SensitiveDataScannerGroupAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetFilter

`func (o *SensitiveDataScannerGroupAttributes) GetFilter() SensitiveDataScannerFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *SensitiveDataScannerGroupAttributes) GetFilterOk() (*SensitiveDataScannerFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *SensitiveDataScannerGroupAttributes) SetFilter(v SensitiveDataScannerFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *SensitiveDataScannerGroupAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetIsEnabled

`func (o *SensitiveDataScannerGroupAttributes) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *SensitiveDataScannerGroupAttributes) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *SensitiveDataScannerGroupAttributes) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *SensitiveDataScannerGroupAttributes) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.

### GetName

`func (o *SensitiveDataScannerGroupAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SensitiveDataScannerGroupAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SensitiveDataScannerGroupAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SensitiveDataScannerGroupAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetProductList

`func (o *SensitiveDataScannerGroupAttributes) GetProductList() []SensitiveDataScannerProduct`

GetProductList returns the ProductList field if non-nil, zero value otherwise.

### GetProductListOk

`func (o *SensitiveDataScannerGroupAttributes) GetProductListOk() (*[]SensitiveDataScannerProduct, bool)`

GetProductListOk returns a tuple with the ProductList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductList

`func (o *SensitiveDataScannerGroupAttributes) SetProductList(v []SensitiveDataScannerProduct)`

SetProductList sets ProductList field to given value.

### HasProductList

`func (o *SensitiveDataScannerGroupAttributes) HasProductList() bool`

HasProductList returns a boolean if a field has been set.

### GetSamplings

`func (o *SensitiveDataScannerGroupAttributes) GetSamplings() []SensitiveDataScannerSamplings`

GetSamplings returns the Samplings field if non-nil, zero value otherwise.

### GetSamplingsOk

`func (o *SensitiveDataScannerGroupAttributes) GetSamplingsOk() (*[]SensitiveDataScannerSamplings, bool)`

GetSamplingsOk returns a tuple with the Samplings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamplings

`func (o *SensitiveDataScannerGroupAttributes) SetSamplings(v []SensitiveDataScannerSamplings)`

SetSamplings sets Samplings field to given value.

### HasSamplings

`func (o *SensitiveDataScannerGroupAttributes) HasSamplings() bool`

HasSamplings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


