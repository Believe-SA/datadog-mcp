# ClickupAPIKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiToken** | **string** | The &#x60;ClickupAPIKey&#x60; &#x60;api_token&#x60;. | 
**Type** | [**ClickupAPIKeyType**](ClickupAPIKeyType.md) |  | 

## Methods

### NewClickupAPIKey

`func NewClickupAPIKey(apiToken string, type_ ClickupAPIKeyType, ) *ClickupAPIKey`

NewClickupAPIKey instantiates a new ClickupAPIKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClickupAPIKeyWithDefaults

`func NewClickupAPIKeyWithDefaults() *ClickupAPIKey`

NewClickupAPIKeyWithDefaults instantiates a new ClickupAPIKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiToken

`func (o *ClickupAPIKey) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *ClickupAPIKey) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *ClickupAPIKey) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.


### GetType

`func (o *ClickupAPIKey) GetType() ClickupAPIKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ClickupAPIKey) GetTypeOk() (*ClickupAPIKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ClickupAPIKey) SetType(v ClickupAPIKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


