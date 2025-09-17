# SensitiveDataScannerConfiguration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | ID of the configuration. | [optional] 
**Type** | Pointer to [**SensitiveDataScannerConfigurationType**](SensitiveDataScannerConfigurationType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_CONFIGURATIONS]

## Methods

### NewSensitiveDataScannerConfiguration

`func NewSensitiveDataScannerConfiguration() *SensitiveDataScannerConfiguration`

NewSensitiveDataScannerConfiguration instantiates a new SensitiveDataScannerConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerConfigurationWithDefaults

`func NewSensitiveDataScannerConfigurationWithDefaults() *SensitiveDataScannerConfiguration`

NewSensitiveDataScannerConfigurationWithDefaults instantiates a new SensitiveDataScannerConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SensitiveDataScannerConfiguration) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerConfiguration) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerConfiguration) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerConfiguration) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerConfiguration) GetType() SensitiveDataScannerConfigurationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerConfiguration) GetTypeOk() (*SensitiveDataScannerConfigurationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerConfiguration) SetType(v SensitiveDataScannerConfigurationType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerConfiguration) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


