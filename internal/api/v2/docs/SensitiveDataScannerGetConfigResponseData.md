# SensitiveDataScannerGetConfigResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to **map[string]interface{}** | Attributes of the Sensitive Data configuration. | [optional] 
**Id** | Pointer to **string** | ID of the configuration. | [optional] 
**Relationships** | Pointer to [**SensitiveDataScannerConfigurationRelationships**](SensitiveDataScannerConfigurationRelationships.md) |  | [optional] 
**Type** | Pointer to [**SensitiveDataScannerConfigurationType**](SensitiveDataScannerConfigurationType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_CONFIGURATIONS]

## Methods

### NewSensitiveDataScannerGetConfigResponseData

`func NewSensitiveDataScannerGetConfigResponseData() *SensitiveDataScannerGetConfigResponseData`

NewSensitiveDataScannerGetConfigResponseData instantiates a new SensitiveDataScannerGetConfigResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGetConfigResponseDataWithDefaults

`func NewSensitiveDataScannerGetConfigResponseDataWithDefaults() *SensitiveDataScannerGetConfigResponseData`

NewSensitiveDataScannerGetConfigResponseDataWithDefaults instantiates a new SensitiveDataScannerGetConfigResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SensitiveDataScannerGetConfigResponseData) GetAttributes() map[string]interface{}`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SensitiveDataScannerGetConfigResponseData) GetAttributesOk() (*map[string]interface{}, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SensitiveDataScannerGetConfigResponseData) SetAttributes(v map[string]interface{})`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SensitiveDataScannerGetConfigResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SensitiveDataScannerGetConfigResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerGetConfigResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerGetConfigResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerGetConfigResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *SensitiveDataScannerGetConfigResponseData) GetRelationships() SensitiveDataScannerConfigurationRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *SensitiveDataScannerGetConfigResponseData) GetRelationshipsOk() (*SensitiveDataScannerConfigurationRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *SensitiveDataScannerGetConfigResponseData) SetRelationships(v SensitiveDataScannerConfigurationRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *SensitiveDataScannerGetConfigResponseData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerGetConfigResponseData) GetType() SensitiveDataScannerConfigurationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerGetConfigResponseData) GetTypeOk() (*SensitiveDataScannerConfigurationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerGetConfigResponseData) SetType(v SensitiveDataScannerConfigurationType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerGetConfigResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


