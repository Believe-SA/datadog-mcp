# AzureUCConfigPairAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Configs** | [**[]AzureUCConfig**](AzureUCConfig.md) | An Azure config. | 
**Id** | Pointer to **string** | The ID of the Azure config pair. | [optional] 

## Methods

### NewAzureUCConfigPairAttributes

`func NewAzureUCConfigPairAttributes(configs []AzureUCConfig, ) *AzureUCConfigPairAttributes`

NewAzureUCConfigPairAttributes instantiates a new AzureUCConfigPairAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureUCConfigPairAttributesWithDefaults

`func NewAzureUCConfigPairAttributesWithDefaults() *AzureUCConfigPairAttributes`

NewAzureUCConfigPairAttributesWithDefaults instantiates a new AzureUCConfigPairAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfigs

`func (o *AzureUCConfigPairAttributes) GetConfigs() []AzureUCConfig`

GetConfigs returns the Configs field if non-nil, zero value otherwise.

### GetConfigsOk

`func (o *AzureUCConfigPairAttributes) GetConfigsOk() (*[]AzureUCConfig, bool)`

GetConfigsOk returns a tuple with the Configs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigs

`func (o *AzureUCConfigPairAttributes) SetConfigs(v []AzureUCConfig)`

SetConfigs sets Configs field to given value.


### GetId

`func (o *AzureUCConfigPairAttributes) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AzureUCConfigPairAttributes) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AzureUCConfigPairAttributes) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AzureUCConfigPairAttributes) HasId() bool`

HasId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


