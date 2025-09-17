# AzureUCConfigPostData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**AzureUCConfigPostRequestAttributes**](AzureUCConfigPostRequestAttributes.md) |  | 
**Type** | [**AzureUCConfigPostRequestType**](AzureUCConfigPostRequestType.md) |  | [default to AZURE_UC_CONFIG_POST_REQUEST]

## Methods

### NewAzureUCConfigPostData

`func NewAzureUCConfigPostData(attributes AzureUCConfigPostRequestAttributes, type_ AzureUCConfigPostRequestType, ) *AzureUCConfigPostData`

NewAzureUCConfigPostData instantiates a new AzureUCConfigPostData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureUCConfigPostDataWithDefaults

`func NewAzureUCConfigPostDataWithDefaults() *AzureUCConfigPostData`

NewAzureUCConfigPostDataWithDefaults instantiates a new AzureUCConfigPostData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AzureUCConfigPostData) GetAttributes() AzureUCConfigPostRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AzureUCConfigPostData) GetAttributesOk() (*AzureUCConfigPostRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AzureUCConfigPostData) SetAttributes(v AzureUCConfigPostRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *AzureUCConfigPostData) GetType() AzureUCConfigPostRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AzureUCConfigPostData) GetTypeOk() (*AzureUCConfigPostRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AzureUCConfigPostData) SetType(v AzureUCConfigPostRequestType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


