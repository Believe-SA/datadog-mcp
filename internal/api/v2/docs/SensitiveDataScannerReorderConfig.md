# SensitiveDataScannerReorderConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | ID of the configuration. | [optional] 
**Relationships** | Pointer to [**SensitiveDataScannerConfigurationRelationships**](SensitiveDataScannerConfigurationRelationships.md) |  | [optional] 
**Type** | Pointer to [**SensitiveDataScannerConfigurationType**](SensitiveDataScannerConfigurationType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_CONFIGURATIONS]

## Methods

### NewSensitiveDataScannerReorderConfig

`func NewSensitiveDataScannerReorderConfig() *SensitiveDataScannerReorderConfig`

NewSensitiveDataScannerReorderConfig instantiates a new SensitiveDataScannerReorderConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerReorderConfigWithDefaults

`func NewSensitiveDataScannerReorderConfigWithDefaults() *SensitiveDataScannerReorderConfig`

NewSensitiveDataScannerReorderConfigWithDefaults instantiates a new SensitiveDataScannerReorderConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SensitiveDataScannerReorderConfig) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerReorderConfig) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerReorderConfig) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerReorderConfig) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *SensitiveDataScannerReorderConfig) GetRelationships() SensitiveDataScannerConfigurationRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *SensitiveDataScannerReorderConfig) GetRelationshipsOk() (*SensitiveDataScannerConfigurationRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *SensitiveDataScannerReorderConfig) SetRelationships(v SensitiveDataScannerConfigurationRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *SensitiveDataScannerReorderConfig) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerReorderConfig) GetType() SensitiveDataScannerConfigurationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerReorderConfig) GetTypeOk() (*SensitiveDataScannerConfigurationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerReorderConfig) SetType(v SensitiveDataScannerConfigurationType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerReorderConfig) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


