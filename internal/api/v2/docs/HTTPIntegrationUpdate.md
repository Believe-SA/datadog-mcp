# HTTPIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BaseUrl** | Pointer to **string** | Base HTTP url for the integration | [optional] 
**Credentials** | Pointer to [**HTTPTokenAuthUpdate**](HTTPTokenAuthUpdate.md) |  | [optional] 
**Type** | [**HTTPIntegrationType**](HTTPIntegrationType.md) |  | 

## Methods

### NewHTTPIntegrationUpdate

`func NewHTTPIntegrationUpdate(type_ HTTPIntegrationType, ) *HTTPIntegrationUpdate`

NewHTTPIntegrationUpdate instantiates a new HTTPIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPIntegrationUpdateWithDefaults

`func NewHTTPIntegrationUpdateWithDefaults() *HTTPIntegrationUpdate`

NewHTTPIntegrationUpdateWithDefaults instantiates a new HTTPIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBaseUrl

`func (o *HTTPIntegrationUpdate) GetBaseUrl() string`

GetBaseUrl returns the BaseUrl field if non-nil, zero value otherwise.

### GetBaseUrlOk

`func (o *HTTPIntegrationUpdate) GetBaseUrlOk() (*string, bool)`

GetBaseUrlOk returns a tuple with the BaseUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseUrl

`func (o *HTTPIntegrationUpdate) SetBaseUrl(v string)`

SetBaseUrl sets BaseUrl field to given value.

### HasBaseUrl

`func (o *HTTPIntegrationUpdate) HasBaseUrl() bool`

HasBaseUrl returns a boolean if a field has been set.

### GetCredentials

`func (o *HTTPIntegrationUpdate) GetCredentials() HTTPTokenAuthUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *HTTPIntegrationUpdate) GetCredentialsOk() (*HTTPTokenAuthUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *HTTPIntegrationUpdate) SetCredentials(v HTTPTokenAuthUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *HTTPIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *HTTPIntegrationUpdate) GetType() HTTPIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HTTPIntegrationUpdate) GetTypeOk() (*HTTPIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HTTPIntegrationUpdate) SetType(v HTTPIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


