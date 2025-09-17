# SensitiveDataScannerGetConfigResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**SensitiveDataScannerGetConfigResponseData**](SensitiveDataScannerGetConfigResponseData.md) |  | [optional] 
**Included** | Pointer to [**[]SensitiveDataScannerGetConfigIncludedItem**](SensitiveDataScannerGetConfigIncludedItem.md) | Included objects from relationships. | [optional] 
**Meta** | Pointer to [**SensitiveDataScannerMeta**](SensitiveDataScannerMeta.md) |  | [optional] 

## Methods

### NewSensitiveDataScannerGetConfigResponse

`func NewSensitiveDataScannerGetConfigResponse() *SensitiveDataScannerGetConfigResponse`

NewSensitiveDataScannerGetConfigResponse instantiates a new SensitiveDataScannerGetConfigResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGetConfigResponseWithDefaults

`func NewSensitiveDataScannerGetConfigResponseWithDefaults() *SensitiveDataScannerGetConfigResponse`

NewSensitiveDataScannerGetConfigResponseWithDefaults instantiates a new SensitiveDataScannerGetConfigResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *SensitiveDataScannerGetConfigResponse) GetData() SensitiveDataScannerGetConfigResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *SensitiveDataScannerGetConfigResponse) GetDataOk() (*SensitiveDataScannerGetConfigResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *SensitiveDataScannerGetConfigResponse) SetData(v SensitiveDataScannerGetConfigResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *SensitiveDataScannerGetConfigResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *SensitiveDataScannerGetConfigResponse) GetIncluded() []SensitiveDataScannerGetConfigIncludedItem`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *SensitiveDataScannerGetConfigResponse) GetIncludedOk() (*[]SensitiveDataScannerGetConfigIncludedItem, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *SensitiveDataScannerGetConfigResponse) SetIncluded(v []SensitiveDataScannerGetConfigIncludedItem)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *SensitiveDataScannerGetConfigResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *SensitiveDataScannerGetConfigResponse) GetMeta() SensitiveDataScannerMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *SensitiveDataScannerGetConfigResponse) GetMetaOk() (*SensitiveDataScannerMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *SensitiveDataScannerGetConfigResponse) SetMeta(v SensitiveDataScannerMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *SensitiveDataScannerGetConfigResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


