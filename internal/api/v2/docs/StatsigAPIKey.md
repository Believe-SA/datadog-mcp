# StatsigAPIKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | **string** | The &#x60;StatsigAPIKey&#x60; &#x60;api_key&#x60;. | 
**Type** | [**StatsigAPIKeyType**](StatsigAPIKeyType.md) |  | 

## Methods

### NewStatsigAPIKey

`func NewStatsigAPIKey(apiKey string, type_ StatsigAPIKeyType, ) *StatsigAPIKey`

NewStatsigAPIKey instantiates a new StatsigAPIKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStatsigAPIKeyWithDefaults

`func NewStatsigAPIKeyWithDefaults() *StatsigAPIKey`

NewStatsigAPIKeyWithDefaults instantiates a new StatsigAPIKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *StatsigAPIKey) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *StatsigAPIKey) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *StatsigAPIKey) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetType

`func (o *StatsigAPIKey) GetType() StatsigAPIKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *StatsigAPIKey) GetTypeOk() (*StatsigAPIKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *StatsigAPIKey) SetType(v StatsigAPIKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


