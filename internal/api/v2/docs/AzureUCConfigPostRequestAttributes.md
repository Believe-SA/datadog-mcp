# AzureUCConfigPostRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | **string** | The tenant ID of the azure account. | 
**ActualBillConfig** | [**BillConfig**](BillConfig.md) |  | 
**AmortizedBillConfig** | [**BillConfig**](BillConfig.md) |  | 
**ClientId** | **string** | The client ID of the azure account. | 
**IsEnabled** | Pointer to **bool** | Whether or not the Cloud Cost Management account is enabled. | [optional] 
**Scope** | **string** | The scope of your observed subscription. | 

## Methods

### NewAzureUCConfigPostRequestAttributes

`func NewAzureUCConfigPostRequestAttributes(accountId string, actualBillConfig BillConfig, amortizedBillConfig BillConfig, clientId string, scope string, ) *AzureUCConfigPostRequestAttributes`

NewAzureUCConfigPostRequestAttributes instantiates a new AzureUCConfigPostRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureUCConfigPostRequestAttributesWithDefaults

`func NewAzureUCConfigPostRequestAttributesWithDefaults() *AzureUCConfigPostRequestAttributes`

NewAzureUCConfigPostRequestAttributesWithDefaults instantiates a new AzureUCConfigPostRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *AzureUCConfigPostRequestAttributes) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *AzureUCConfigPostRequestAttributes) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *AzureUCConfigPostRequestAttributes) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.


### GetActualBillConfig

`func (o *AzureUCConfigPostRequestAttributes) GetActualBillConfig() BillConfig`

GetActualBillConfig returns the ActualBillConfig field if non-nil, zero value otherwise.

### GetActualBillConfigOk

`func (o *AzureUCConfigPostRequestAttributes) GetActualBillConfigOk() (*BillConfig, bool)`

GetActualBillConfigOk returns a tuple with the ActualBillConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActualBillConfig

`func (o *AzureUCConfigPostRequestAttributes) SetActualBillConfig(v BillConfig)`

SetActualBillConfig sets ActualBillConfig field to given value.


### GetAmortizedBillConfig

`func (o *AzureUCConfigPostRequestAttributes) GetAmortizedBillConfig() BillConfig`

GetAmortizedBillConfig returns the AmortizedBillConfig field if non-nil, zero value otherwise.

### GetAmortizedBillConfigOk

`func (o *AzureUCConfigPostRequestAttributes) GetAmortizedBillConfigOk() (*BillConfig, bool)`

GetAmortizedBillConfigOk returns a tuple with the AmortizedBillConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmortizedBillConfig

`func (o *AzureUCConfigPostRequestAttributes) SetAmortizedBillConfig(v BillConfig)`

SetAmortizedBillConfig sets AmortizedBillConfig field to given value.


### GetClientId

`func (o *AzureUCConfigPostRequestAttributes) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *AzureUCConfigPostRequestAttributes) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *AzureUCConfigPostRequestAttributes) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetIsEnabled

`func (o *AzureUCConfigPostRequestAttributes) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *AzureUCConfigPostRequestAttributes) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *AzureUCConfigPostRequestAttributes) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *AzureUCConfigPostRequestAttributes) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.

### GetScope

`func (o *AzureUCConfigPostRequestAttributes) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *AzureUCConfigPostRequestAttributes) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *AzureUCConfigPostRequestAttributes) SetScope(v string)`

SetScope sets Scope field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


