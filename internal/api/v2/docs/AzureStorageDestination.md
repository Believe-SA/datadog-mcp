# AzureStorageDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BlobPrefix** | Pointer to **string** | Optional prefix for blobs written to the container. | [optional] 
**ContainerName** | **string** | The name of the Azure Blob Storage container to store logs in. | 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**AzureStorageDestinationType**](AzureStorageDestinationType.md) |  | [default to AZURE_STORAGE]

## Methods

### NewAzureStorageDestination

`func NewAzureStorageDestination(containerName string, id string, inputs []string, type_ AzureStorageDestinationType, ) *AzureStorageDestination`

NewAzureStorageDestination instantiates a new AzureStorageDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureStorageDestinationWithDefaults

`func NewAzureStorageDestinationWithDefaults() *AzureStorageDestination`

NewAzureStorageDestinationWithDefaults instantiates a new AzureStorageDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBlobPrefix

`func (o *AzureStorageDestination) GetBlobPrefix() string`

GetBlobPrefix returns the BlobPrefix field if non-nil, zero value otherwise.

### GetBlobPrefixOk

`func (o *AzureStorageDestination) GetBlobPrefixOk() (*string, bool)`

GetBlobPrefixOk returns a tuple with the BlobPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlobPrefix

`func (o *AzureStorageDestination) SetBlobPrefix(v string)`

SetBlobPrefix sets BlobPrefix field to given value.

### HasBlobPrefix

`func (o *AzureStorageDestination) HasBlobPrefix() bool`

HasBlobPrefix returns a boolean if a field has been set.

### GetContainerName

`func (o *AzureStorageDestination) GetContainerName() string`

GetContainerName returns the ContainerName field if non-nil, zero value otherwise.

### GetContainerNameOk

`func (o *AzureStorageDestination) GetContainerNameOk() (*string, bool)`

GetContainerNameOk returns a tuple with the ContainerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerName

`func (o *AzureStorageDestination) SetContainerName(v string)`

SetContainerName sets ContainerName field to given value.


### GetId

`func (o *AzureStorageDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AzureStorageDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AzureStorageDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *AzureStorageDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *AzureStorageDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *AzureStorageDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *AzureStorageDestination) GetType() AzureStorageDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AzureStorageDestination) GetTypeOk() (*AzureStorageDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AzureStorageDestination) SetType(v AzureStorageDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


