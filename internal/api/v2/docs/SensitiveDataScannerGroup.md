# SensitiveDataScannerGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | ID of the group. | [optional] 
**Type** | Pointer to [**SensitiveDataScannerGroupType**](SensitiveDataScannerGroupType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_GROUP]

## Methods

### NewSensitiveDataScannerGroup

`func NewSensitiveDataScannerGroup() *SensitiveDataScannerGroup`

NewSensitiveDataScannerGroup instantiates a new SensitiveDataScannerGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGroupWithDefaults

`func NewSensitiveDataScannerGroupWithDefaults() *SensitiveDataScannerGroup`

NewSensitiveDataScannerGroupWithDefaults instantiates a new SensitiveDataScannerGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SensitiveDataScannerGroup) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerGroup) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerGroup) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerGroup) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerGroup) GetType() SensitiveDataScannerGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerGroup) GetTypeOk() (*SensitiveDataScannerGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerGroup) SetType(v SensitiveDataScannerGroupType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerGroup) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


