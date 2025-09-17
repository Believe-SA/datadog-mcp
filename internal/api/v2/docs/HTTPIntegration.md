# HTTPIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BaseUrl** | **string** | Base HTTP url for the integration | 
**Credentials** | [**HTTPTokenAuth**](HTTPTokenAuth.md) |  | 
**Type** | [**HTTPIntegrationType**](HTTPIntegrationType.md) |  | 

## Methods

### NewHTTPIntegration

`func NewHTTPIntegration(baseUrl string, credentials HTTPTokenAuth, type_ HTTPIntegrationType, ) *HTTPIntegration`

NewHTTPIntegration instantiates a new HTTPIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPIntegrationWithDefaults

`func NewHTTPIntegrationWithDefaults() *HTTPIntegration`

NewHTTPIntegrationWithDefaults instantiates a new HTTPIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBaseUrl

`func (o *HTTPIntegration) GetBaseUrl() string`

GetBaseUrl returns the BaseUrl field if non-nil, zero value otherwise.

### GetBaseUrlOk

`func (o *HTTPIntegration) GetBaseUrlOk() (*string, bool)`

GetBaseUrlOk returns a tuple with the BaseUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseUrl

`func (o *HTTPIntegration) SetBaseUrl(v string)`

SetBaseUrl sets BaseUrl field to given value.


### GetCredentials

`func (o *HTTPIntegration) GetCredentials() HTTPTokenAuth`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *HTTPIntegration) GetCredentialsOk() (*HTTPTokenAuth, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *HTTPIntegration) SetCredentials(v HTTPTokenAuth)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *HTTPIntegration) GetType() HTTPIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HTTPIntegration) GetTypeOk() (*HTTPIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HTTPIntegration) SetType(v HTTPIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


