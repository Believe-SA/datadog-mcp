# SensitiveDataScannerSamplings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Product** | Pointer to [**SensitiveDataScannerProduct**](SensitiveDataScannerProduct.md) |  | [optional] [default to LOGS]
**Rate** | Pointer to **float64** | Rate at which data in product type will be scanned, as a percentage. | [optional] 

## Methods

### NewSensitiveDataScannerSamplings

`func NewSensitiveDataScannerSamplings() *SensitiveDataScannerSamplings`

NewSensitiveDataScannerSamplings instantiates a new SensitiveDataScannerSamplings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerSamplingsWithDefaults

`func NewSensitiveDataScannerSamplingsWithDefaults() *SensitiveDataScannerSamplings`

NewSensitiveDataScannerSamplingsWithDefaults instantiates a new SensitiveDataScannerSamplings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProduct

`func (o *SensitiveDataScannerSamplings) GetProduct() SensitiveDataScannerProduct`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *SensitiveDataScannerSamplings) GetProductOk() (*SensitiveDataScannerProduct, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *SensitiveDataScannerSamplings) SetProduct(v SensitiveDataScannerProduct)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *SensitiveDataScannerSamplings) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetRate

`func (o *SensitiveDataScannerSamplings) GetRate() float64`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *SensitiveDataScannerSamplings) GetRateOk() (*float64, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *SensitiveDataScannerSamplings) SetRate(v float64)`

SetRate sets Rate field to given value.

### HasRate

`func (o *SensitiveDataScannerSamplings) HasRate() bool`

HasRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


