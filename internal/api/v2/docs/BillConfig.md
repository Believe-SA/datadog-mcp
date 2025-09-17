# BillConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExportName** | **string** | The name of the configured Azure Export. | 
**ExportPath** | **string** | The path where the Azure Export is saved. | 
**StorageAccount** | **string** | The name of the storage account where the Azure Export is saved. | 
**StorageContainer** | **string** | The name of the storage container where the Azure Export is saved. | 

## Methods

### NewBillConfig

`func NewBillConfig(exportName string, exportPath string, storageAccount string, storageContainer string, ) *BillConfig`

NewBillConfig instantiates a new BillConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBillConfigWithDefaults

`func NewBillConfigWithDefaults() *BillConfig`

NewBillConfigWithDefaults instantiates a new BillConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExportName

`func (o *BillConfig) GetExportName() string`

GetExportName returns the ExportName field if non-nil, zero value otherwise.

### GetExportNameOk

`func (o *BillConfig) GetExportNameOk() (*string, bool)`

GetExportNameOk returns a tuple with the ExportName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportName

`func (o *BillConfig) SetExportName(v string)`

SetExportName sets ExportName field to given value.


### GetExportPath

`func (o *BillConfig) GetExportPath() string`

GetExportPath returns the ExportPath field if non-nil, zero value otherwise.

### GetExportPathOk

`func (o *BillConfig) GetExportPathOk() (*string, bool)`

GetExportPathOk returns a tuple with the ExportPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportPath

`func (o *BillConfig) SetExportPath(v string)`

SetExportPath sets ExportPath field to given value.


### GetStorageAccount

`func (o *BillConfig) GetStorageAccount() string`

GetStorageAccount returns the StorageAccount field if non-nil, zero value otherwise.

### GetStorageAccountOk

`func (o *BillConfig) GetStorageAccountOk() (*string, bool)`

GetStorageAccountOk returns a tuple with the StorageAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageAccount

`func (o *BillConfig) SetStorageAccount(v string)`

SetStorageAccount sets StorageAccount field to given value.


### GetStorageContainer

`func (o *BillConfig) GetStorageContainer() string`

GetStorageContainer returns the StorageContainer field if non-nil, zero value otherwise.

### GetStorageContainerOk

`func (o *BillConfig) GetStorageContainerOk() (*string, bool)`

GetStorageContainerOk returns a tuple with the StorageContainer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageContainer

`func (o *BillConfig) SetStorageContainer(v string)`

SetStorageContainer sets StorageContainer field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


