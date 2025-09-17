# DatadogAPIKeyUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | Pointer to **string** | The &#x60;DatadogAPIKeyUpdate&#x60; &#x60;api_key&#x60;. | [optional] 
**AppKey** | Pointer to **string** | The &#x60;DatadogAPIKeyUpdate&#x60; &#x60;app_key&#x60;. | [optional] 
**Datacenter** | Pointer to **string** | The &#x60;DatadogAPIKeyUpdate&#x60; &#x60;datacenter&#x60;. | [optional] 
**Subdomain** | Pointer to **string** | Custom subdomain used for Datadog URLs generated with this Connection. For example, if this org uses &#x60;https://acme.datadoghq.com&#x60; to access Datadog, set this field to &#x60;acme&#x60;. If this field is omitted, generated URLs will use the default site URL for its datacenter (see [https://docs.datadoghq.com/getting_started/site](https://docs.datadoghq.com/getting_started/site)). | [optional] 
**Type** | [**DatadogAPIKeyType**](DatadogAPIKeyType.md) |  | 

## Methods

### NewDatadogAPIKeyUpdate

`func NewDatadogAPIKeyUpdate(type_ DatadogAPIKeyType, ) *DatadogAPIKeyUpdate`

NewDatadogAPIKeyUpdate instantiates a new DatadogAPIKeyUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatadogAPIKeyUpdateWithDefaults

`func NewDatadogAPIKeyUpdateWithDefaults() *DatadogAPIKeyUpdate`

NewDatadogAPIKeyUpdateWithDefaults instantiates a new DatadogAPIKeyUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *DatadogAPIKeyUpdate) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *DatadogAPIKeyUpdate) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *DatadogAPIKeyUpdate) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.

### HasApiKey

`func (o *DatadogAPIKeyUpdate) HasApiKey() bool`

HasApiKey returns a boolean if a field has been set.

### GetAppKey

`func (o *DatadogAPIKeyUpdate) GetAppKey() string`

GetAppKey returns the AppKey field if non-nil, zero value otherwise.

### GetAppKeyOk

`func (o *DatadogAPIKeyUpdate) GetAppKeyOk() (*string, bool)`

GetAppKeyOk returns a tuple with the AppKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppKey

`func (o *DatadogAPIKeyUpdate) SetAppKey(v string)`

SetAppKey sets AppKey field to given value.

### HasAppKey

`func (o *DatadogAPIKeyUpdate) HasAppKey() bool`

HasAppKey returns a boolean if a field has been set.

### GetDatacenter

`func (o *DatadogAPIKeyUpdate) GetDatacenter() string`

GetDatacenter returns the Datacenter field if non-nil, zero value otherwise.

### GetDatacenterOk

`func (o *DatadogAPIKeyUpdate) GetDatacenterOk() (*string, bool)`

GetDatacenterOk returns a tuple with the Datacenter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatacenter

`func (o *DatadogAPIKeyUpdate) SetDatacenter(v string)`

SetDatacenter sets Datacenter field to given value.

### HasDatacenter

`func (o *DatadogAPIKeyUpdate) HasDatacenter() bool`

HasDatacenter returns a boolean if a field has been set.

### GetSubdomain

`func (o *DatadogAPIKeyUpdate) GetSubdomain() string`

GetSubdomain returns the Subdomain field if non-nil, zero value otherwise.

### GetSubdomainOk

`func (o *DatadogAPIKeyUpdate) GetSubdomainOk() (*string, bool)`

GetSubdomainOk returns a tuple with the Subdomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubdomain

`func (o *DatadogAPIKeyUpdate) SetSubdomain(v string)`

SetSubdomain sets Subdomain field to given value.

### HasSubdomain

`func (o *DatadogAPIKeyUpdate) HasSubdomain() bool`

HasSubdomain returns a boolean if a field has been set.

### GetType

`func (o *DatadogAPIKeyUpdate) GetType() DatadogAPIKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DatadogAPIKeyUpdate) GetTypeOk() (*DatadogAPIKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DatadogAPIKeyUpdate) SetType(v DatadogAPIKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


