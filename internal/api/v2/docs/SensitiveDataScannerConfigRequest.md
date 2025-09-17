# SensitiveDataScannerConfigRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**SensitiveDataScannerReorderConfig**](SensitiveDataScannerReorderConfig.md) |  | 
**Meta** | [**SensitiveDataScannerMetaVersionOnly**](SensitiveDataScannerMetaVersionOnly.md) |  | 

## Methods

### NewSensitiveDataScannerConfigRequest

`func NewSensitiveDataScannerConfigRequest(data SensitiveDataScannerReorderConfig, meta SensitiveDataScannerMetaVersionOnly, ) *SensitiveDataScannerConfigRequest`

NewSensitiveDataScannerConfigRequest instantiates a new SensitiveDataScannerConfigRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerConfigRequestWithDefaults

`func NewSensitiveDataScannerConfigRequestWithDefaults() *SensitiveDataScannerConfigRequest`

NewSensitiveDataScannerConfigRequestWithDefaults instantiates a new SensitiveDataScannerConfigRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *SensitiveDataScannerConfigRequest) GetData() SensitiveDataScannerReorderConfig`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *SensitiveDataScannerConfigRequest) GetDataOk() (*SensitiveDataScannerReorderConfig, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *SensitiveDataScannerConfigRequest) SetData(v SensitiveDataScannerReorderConfig)`

SetData sets Data field to given value.


### GetMeta

`func (o *SensitiveDataScannerConfigRequest) GetMeta() SensitiveDataScannerMetaVersionOnly`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *SensitiveDataScannerConfigRequest) GetMetaOk() (*SensitiveDataScannerMetaVersionOnly, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *SensitiveDataScannerConfigRequest) SetMeta(v SensitiveDataScannerMetaVersionOnly)`

SetMeta sets Meta field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


