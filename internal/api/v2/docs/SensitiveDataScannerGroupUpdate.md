# SensitiveDataScannerGroupUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SensitiveDataScannerGroupAttributes**](SensitiveDataScannerGroupAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the group. | [optional] 
**Relationships** | Pointer to [**SensitiveDataScannerGroupRelationships**](SensitiveDataScannerGroupRelationships.md) |  | [optional] 
**Type** | Pointer to [**SensitiveDataScannerGroupType**](SensitiveDataScannerGroupType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_GROUP]

## Methods

### NewSensitiveDataScannerGroupUpdate

`func NewSensitiveDataScannerGroupUpdate() *SensitiveDataScannerGroupUpdate`

NewSensitiveDataScannerGroupUpdate instantiates a new SensitiveDataScannerGroupUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGroupUpdateWithDefaults

`func NewSensitiveDataScannerGroupUpdateWithDefaults() *SensitiveDataScannerGroupUpdate`

NewSensitiveDataScannerGroupUpdateWithDefaults instantiates a new SensitiveDataScannerGroupUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SensitiveDataScannerGroupUpdate) GetAttributes() SensitiveDataScannerGroupAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SensitiveDataScannerGroupUpdate) GetAttributesOk() (*SensitiveDataScannerGroupAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SensitiveDataScannerGroupUpdate) SetAttributes(v SensitiveDataScannerGroupAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SensitiveDataScannerGroupUpdate) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SensitiveDataScannerGroupUpdate) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerGroupUpdate) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerGroupUpdate) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerGroupUpdate) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *SensitiveDataScannerGroupUpdate) GetRelationships() SensitiveDataScannerGroupRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *SensitiveDataScannerGroupUpdate) GetRelationshipsOk() (*SensitiveDataScannerGroupRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *SensitiveDataScannerGroupUpdate) SetRelationships(v SensitiveDataScannerGroupRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *SensitiveDataScannerGroupUpdate) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerGroupUpdate) GetType() SensitiveDataScannerGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerGroupUpdate) GetTypeOk() (*SensitiveDataScannerGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerGroupUpdate) SetType(v SensitiveDataScannerGroupType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerGroupUpdate) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


