# AzureUCConfigPatchData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**AzureUCConfigPatchRequestAttributes**](AzureUCConfigPatchRequestAttributes.md) |  | 
**Type** | [**AzureUCConfigPatchRequestType**](AzureUCConfigPatchRequestType.md) |  | [default to AZURE_UC_CONFIG_PATCH_REQUEST]

## Methods

### NewAzureUCConfigPatchData

`func NewAzureUCConfigPatchData(attributes AzureUCConfigPatchRequestAttributes, type_ AzureUCConfigPatchRequestType, ) *AzureUCConfigPatchData`

NewAzureUCConfigPatchData instantiates a new AzureUCConfigPatchData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureUCConfigPatchDataWithDefaults

`func NewAzureUCConfigPatchDataWithDefaults() *AzureUCConfigPatchData`

NewAzureUCConfigPatchDataWithDefaults instantiates a new AzureUCConfigPatchData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AzureUCConfigPatchData) GetAttributes() AzureUCConfigPatchRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AzureUCConfigPatchData) GetAttributesOk() (*AzureUCConfigPatchRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AzureUCConfigPatchData) SetAttributes(v AzureUCConfigPatchRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *AzureUCConfigPatchData) GetType() AzureUCConfigPatchRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AzureUCConfigPatchData) GetTypeOk() (*AzureUCConfigPatchRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AzureUCConfigPatchData) SetType(v AzureUCConfigPatchRequestType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


