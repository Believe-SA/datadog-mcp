# AzureUCConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | **string** | The tenant ID of the azure account. | 
**ClientId** | **string** | The client ID of the Azure account. | 
**CreatedAt** | Pointer to **string** | The timestamp when the Azure config was created. | [optional] 
**DatasetType** | **string** | The dataset type of the Azure config. | 
**ErrorMessages** | Pointer to **[]string** | The error messages for the Azure config. | [optional] 
**ExportName** | **string** | The name of the configured Azure Export. | 
**ExportPath** | **string** | The path where the Azure Export is saved. | 
**Id** | Pointer to **string** | The ID of the Azure config. | [optional] 
**Months** | Pointer to **int32** | The number of months the report has been backfilled. | [optional] 
**Scope** | **string** | The scope of your observed subscription. | 
**Status** | **string** | The status of the Azure config. | 
**StatusUpdatedAt** | Pointer to **string** | The timestamp when the Azure config status was last updated. | [optional] 
**StorageAccount** | **string** | The name of the storage account where the Azure Export is saved. | 
**StorageContainer** | **string** | The name of the storage container where the Azure Export is saved. | 
**UpdatedAt** | Pointer to **string** | The timestamp when the Azure config was last updated. | [optional] 

## Methods

### NewAzureUCConfig

`func NewAzureUCConfig(accountId string, clientId string, datasetType string, exportName string, exportPath string, scope string, status string, storageAccount string, storageContainer string, ) *AzureUCConfig`

NewAzureUCConfig instantiates a new AzureUCConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureUCConfigWithDefaults

`func NewAzureUCConfigWithDefaults() *AzureUCConfig`

NewAzureUCConfigWithDefaults instantiates a new AzureUCConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *AzureUCConfig) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *AzureUCConfig) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *AzureUCConfig) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.


### GetClientId

`func (o *AzureUCConfig) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *AzureUCConfig) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *AzureUCConfig) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetCreatedAt

`func (o *AzureUCConfig) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *AzureUCConfig) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *AzureUCConfig) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *AzureUCConfig) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDatasetType

`func (o *AzureUCConfig) GetDatasetType() string`

GetDatasetType returns the DatasetType field if non-nil, zero value otherwise.

### GetDatasetTypeOk

`func (o *AzureUCConfig) GetDatasetTypeOk() (*string, bool)`

GetDatasetTypeOk returns a tuple with the DatasetType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatasetType

`func (o *AzureUCConfig) SetDatasetType(v string)`

SetDatasetType sets DatasetType field to given value.


### GetErrorMessages

`func (o *AzureUCConfig) GetErrorMessages() []string`

GetErrorMessages returns the ErrorMessages field if non-nil, zero value otherwise.

### GetErrorMessagesOk

`func (o *AzureUCConfig) GetErrorMessagesOk() (*[]string, bool)`

GetErrorMessagesOk returns a tuple with the ErrorMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessages

`func (o *AzureUCConfig) SetErrorMessages(v []string)`

SetErrorMessages sets ErrorMessages field to given value.

### HasErrorMessages

`func (o *AzureUCConfig) HasErrorMessages() bool`

HasErrorMessages returns a boolean if a field has been set.

### GetExportName

`func (o *AzureUCConfig) GetExportName() string`

GetExportName returns the ExportName field if non-nil, zero value otherwise.

### GetExportNameOk

`func (o *AzureUCConfig) GetExportNameOk() (*string, bool)`

GetExportNameOk returns a tuple with the ExportName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportName

`func (o *AzureUCConfig) SetExportName(v string)`

SetExportName sets ExportName field to given value.


### GetExportPath

`func (o *AzureUCConfig) GetExportPath() string`

GetExportPath returns the ExportPath field if non-nil, zero value otherwise.

### GetExportPathOk

`func (o *AzureUCConfig) GetExportPathOk() (*string, bool)`

GetExportPathOk returns a tuple with the ExportPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportPath

`func (o *AzureUCConfig) SetExportPath(v string)`

SetExportPath sets ExportPath field to given value.


### GetId

`func (o *AzureUCConfig) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AzureUCConfig) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AzureUCConfig) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AzureUCConfig) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMonths

`func (o *AzureUCConfig) GetMonths() int32`

GetMonths returns the Months field if non-nil, zero value otherwise.

### GetMonthsOk

`func (o *AzureUCConfig) GetMonthsOk() (*int32, bool)`

GetMonthsOk returns a tuple with the Months field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonths

`func (o *AzureUCConfig) SetMonths(v int32)`

SetMonths sets Months field to given value.

### HasMonths

`func (o *AzureUCConfig) HasMonths() bool`

HasMonths returns a boolean if a field has been set.

### GetScope

`func (o *AzureUCConfig) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *AzureUCConfig) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *AzureUCConfig) SetScope(v string)`

SetScope sets Scope field to given value.


### GetStatus

`func (o *AzureUCConfig) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AzureUCConfig) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AzureUCConfig) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetStatusUpdatedAt

`func (o *AzureUCConfig) GetStatusUpdatedAt() string`

GetStatusUpdatedAt returns the StatusUpdatedAt field if non-nil, zero value otherwise.

### GetStatusUpdatedAtOk

`func (o *AzureUCConfig) GetStatusUpdatedAtOk() (*string, bool)`

GetStatusUpdatedAtOk returns a tuple with the StatusUpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusUpdatedAt

`func (o *AzureUCConfig) SetStatusUpdatedAt(v string)`

SetStatusUpdatedAt sets StatusUpdatedAt field to given value.

### HasStatusUpdatedAt

`func (o *AzureUCConfig) HasStatusUpdatedAt() bool`

HasStatusUpdatedAt returns a boolean if a field has been set.

### GetStorageAccount

`func (o *AzureUCConfig) GetStorageAccount() string`

GetStorageAccount returns the StorageAccount field if non-nil, zero value otherwise.

### GetStorageAccountOk

`func (o *AzureUCConfig) GetStorageAccountOk() (*string, bool)`

GetStorageAccountOk returns a tuple with the StorageAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageAccount

`func (o *AzureUCConfig) SetStorageAccount(v string)`

SetStorageAccount sets StorageAccount field to given value.


### GetStorageContainer

`func (o *AzureUCConfig) GetStorageContainer() string`

GetStorageContainer returns the StorageContainer field if non-nil, zero value otherwise.

### GetStorageContainerOk

`func (o *AzureUCConfig) GetStorageContainerOk() (*string, bool)`

GetStorageContainerOk returns a tuple with the StorageContainer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageContainer

`func (o *AzureUCConfig) SetStorageContainer(v string)`

SetStorageContainer sets StorageContainer field to given value.


### GetUpdatedAt

`func (o *AzureUCConfig) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *AzureUCConfig) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *AzureUCConfig) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *AzureUCConfig) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


