# AzureUCConfigPair

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**AzureUCConfigPairAttributes**](AzureUCConfigPairAttributes.md) |  | 
**Id** | Pointer to **string** | The ID of Cloud Cost Management account. | [optional] 
**Type** | [**AzureUCConfigPairType**](AzureUCConfigPairType.md) |  | [default to AZURE_UC_CONFIGS]

## Methods

### NewAzureUCConfigPair

`func NewAzureUCConfigPair(attributes AzureUCConfigPairAttributes, type_ AzureUCConfigPairType, ) *AzureUCConfigPair`

NewAzureUCConfigPair instantiates a new AzureUCConfigPair object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureUCConfigPairWithDefaults

`func NewAzureUCConfigPairWithDefaults() *AzureUCConfigPair`

NewAzureUCConfigPairWithDefaults instantiates a new AzureUCConfigPair object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AzureUCConfigPair) GetAttributes() AzureUCConfigPairAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AzureUCConfigPair) GetAttributesOk() (*AzureUCConfigPairAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AzureUCConfigPair) SetAttributes(v AzureUCConfigPairAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *AzureUCConfigPair) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AzureUCConfigPair) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AzureUCConfigPair) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AzureUCConfigPair) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *AzureUCConfigPair) GetType() AzureUCConfigPairType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AzureUCConfigPair) GetTypeOk() (*AzureUCConfigPairType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AzureUCConfigPair) SetType(v AzureUCConfigPairType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


