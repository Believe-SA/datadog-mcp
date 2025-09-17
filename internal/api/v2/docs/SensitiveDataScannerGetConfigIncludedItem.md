# SensitiveDataScannerGetConfigIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SensitiveDataScannerGroupAttributes**](SensitiveDataScannerGroupAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the group. | [optional] 
**Relationships** | Pointer to [**SensitiveDataScannerGroupRelationships**](SensitiveDataScannerGroupRelationships.md) |  | [optional] 
**Type** | Pointer to [**SensitiveDataScannerGroupType**](SensitiveDataScannerGroupType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_GROUP]

## Methods

### NewSensitiveDataScannerGetConfigIncludedItem

`func NewSensitiveDataScannerGetConfigIncludedItem() *SensitiveDataScannerGetConfigIncludedItem`

NewSensitiveDataScannerGetConfigIncludedItem instantiates a new SensitiveDataScannerGetConfigIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGetConfigIncludedItemWithDefaults

`func NewSensitiveDataScannerGetConfigIncludedItemWithDefaults() *SensitiveDataScannerGetConfigIncludedItem`

NewSensitiveDataScannerGetConfigIncludedItemWithDefaults instantiates a new SensitiveDataScannerGetConfigIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SensitiveDataScannerGetConfigIncludedItem) GetAttributes() SensitiveDataScannerGroupAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SensitiveDataScannerGetConfigIncludedItem) GetAttributesOk() (*SensitiveDataScannerGroupAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SensitiveDataScannerGetConfigIncludedItem) SetAttributes(v SensitiveDataScannerGroupAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SensitiveDataScannerGetConfigIncludedItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SensitiveDataScannerGetConfigIncludedItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerGetConfigIncludedItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerGetConfigIncludedItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerGetConfigIncludedItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *SensitiveDataScannerGetConfigIncludedItem) GetRelationships() SensitiveDataScannerGroupRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *SensitiveDataScannerGetConfigIncludedItem) GetRelationshipsOk() (*SensitiveDataScannerGroupRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *SensitiveDataScannerGetConfigIncludedItem) SetRelationships(v SensitiveDataScannerGroupRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *SensitiveDataScannerGetConfigIncludedItem) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerGetConfigIncludedItem) GetType() SensitiveDataScannerGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerGetConfigIncludedItem) GetTypeOk() (*SensitiveDataScannerGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerGetConfigIncludedItem) SetType(v SensitiveDataScannerGroupType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerGetConfigIncludedItem) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


