# SensitiveDataScannerGroupResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SensitiveDataScannerGroupAttributes**](SensitiveDataScannerGroupAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the group. | [optional] 
**Relationships** | Pointer to [**SensitiveDataScannerGroupRelationships**](SensitiveDataScannerGroupRelationships.md) |  | [optional] 
**Type** | Pointer to [**SensitiveDataScannerGroupType**](SensitiveDataScannerGroupType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_GROUP]

## Methods

### NewSensitiveDataScannerGroupResponse

`func NewSensitiveDataScannerGroupResponse() *SensitiveDataScannerGroupResponse`

NewSensitiveDataScannerGroupResponse instantiates a new SensitiveDataScannerGroupResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGroupResponseWithDefaults

`func NewSensitiveDataScannerGroupResponseWithDefaults() *SensitiveDataScannerGroupResponse`

NewSensitiveDataScannerGroupResponseWithDefaults instantiates a new SensitiveDataScannerGroupResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SensitiveDataScannerGroupResponse) GetAttributes() SensitiveDataScannerGroupAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SensitiveDataScannerGroupResponse) GetAttributesOk() (*SensitiveDataScannerGroupAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SensitiveDataScannerGroupResponse) SetAttributes(v SensitiveDataScannerGroupAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SensitiveDataScannerGroupResponse) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SensitiveDataScannerGroupResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerGroupResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerGroupResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerGroupResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *SensitiveDataScannerGroupResponse) GetRelationships() SensitiveDataScannerGroupRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *SensitiveDataScannerGroupResponse) GetRelationshipsOk() (*SensitiveDataScannerGroupRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *SensitiveDataScannerGroupResponse) SetRelationships(v SensitiveDataScannerGroupRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *SensitiveDataScannerGroupResponse) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerGroupResponse) GetType() SensitiveDataScannerGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerGroupResponse) GetTypeOk() (*SensitiveDataScannerGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerGroupResponse) SetType(v SensitiveDataScannerGroupType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerGroupResponse) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


