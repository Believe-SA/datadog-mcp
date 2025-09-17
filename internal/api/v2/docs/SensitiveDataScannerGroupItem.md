# SensitiveDataScannerGroupItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | ID of the group. | [optional] 
**Type** | Pointer to [**SensitiveDataScannerGroupType**](SensitiveDataScannerGroupType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_GROUP]

## Methods

### NewSensitiveDataScannerGroupItem

`func NewSensitiveDataScannerGroupItem() *SensitiveDataScannerGroupItem`

NewSensitiveDataScannerGroupItem instantiates a new SensitiveDataScannerGroupItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerGroupItemWithDefaults

`func NewSensitiveDataScannerGroupItemWithDefaults() *SensitiveDataScannerGroupItem`

NewSensitiveDataScannerGroupItemWithDefaults instantiates a new SensitiveDataScannerGroupItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SensitiveDataScannerGroupItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerGroupItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerGroupItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerGroupItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerGroupItem) GetType() SensitiveDataScannerGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerGroupItem) GetTypeOk() (*SensitiveDataScannerGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerGroupItem) SetType(v SensitiveDataScannerGroupType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerGroupItem) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


