# SensitiveDataScannerGroupCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**SensitiveDataScannerGroupAttributes**](SensitiveDataScannerGroupAttributes.md) |  | 
**Relationships** | Pointer to [**SensitiveDataScannerGroupRelationships**](SensitiveDataScannerGroupRelationships.md) |  | [optional] 
**Type** | [**SensitiveDataScannerGroupType**](SensitiveDataScannerGroupType.md) |  | [default to SENSITIVE_DATA_SCANNER_GROUP]

## Methods

### NewSensitiveDataScannerGroupCreate

`func NewSensitiveDataScannerGroupCreate(attributes SensitiveDataScannerGroupAttributes, type_ SensitiveDataScannerGroupType, ) *SensitiveDataScannerGroupCreate`

NewSensitiveDataScannerGroupCreate instantiates a new SensitiveDataScannerGroupCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGroupCreateWithDefaults

`func NewSensitiveDataScannerGroupCreateWithDefaults() *SensitiveDataScannerGroupCreate`

NewSensitiveDataScannerGroupCreateWithDefaults instantiates a new SensitiveDataScannerGroupCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SensitiveDataScannerGroupCreate) GetAttributes() SensitiveDataScannerGroupAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SensitiveDataScannerGroupCreate) GetAttributesOk() (*SensitiveDataScannerGroupAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SensitiveDataScannerGroupCreate) SetAttributes(v SensitiveDataScannerGroupAttributes)`

SetAttributes sets Attributes field to given value.


### GetRelationships

`func (o *SensitiveDataScannerGroupCreate) GetRelationships() SensitiveDataScannerGroupRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *SensitiveDataScannerGroupCreate) GetRelationshipsOk() (*SensitiveDataScannerGroupRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *SensitiveDataScannerGroupCreate) SetRelationships(v SensitiveDataScannerGroupRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *SensitiveDataScannerGroupCreate) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerGroupCreate) GetType() SensitiveDataScannerGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerGroupCreate) GetTypeOk() (*SensitiveDataScannerGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerGroupCreate) SetType(v SensitiveDataScannerGroupType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


