# LogsArchiveEncryptionS3

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | Pointer to **string** | An Amazon Resource Name (ARN) used to identify an AWS KMS key. | [optional] 
**Type** | [**LogsArchiveEncryptionS3Type**](LogsArchiveEncryptionS3Type.md) |  | 

## Methods

### NewLogsArchiveEncryptionS3

`func NewLogsArchiveEncryptionS3(type_ LogsArchiveEncryptionS3Type, ) *LogsArchiveEncryptionS3`

NewLogsArchiveEncryptionS3 instantiates a new LogsArchiveEncryptionS3 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLogsArchiveEncryptionS3WithDefaults

`func NewLogsArchiveEncryptionS3WithDefaults() *LogsArchiveEncryptionS3`

NewLogsArchiveEncryptionS3WithDefaults instantiates a new LogsArchiveEncryptionS3 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *LogsArchiveEncryptionS3) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *LogsArchiveEncryptionS3) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *LogsArchiveEncryptionS3) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *LogsArchiveEncryptionS3) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetType

`func (o *LogsArchiveEncryptionS3) GetType() LogsArchiveEncryptionS3Type`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LogsArchiveEncryptionS3) GetTypeOk() (*LogsArchiveEncryptionS3Type, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LogsArchiveEncryptionS3) SetType(v LogsArchiveEncryptionS3Type)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


