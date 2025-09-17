# CloudflareIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**CloudflareCredentialsUpdate**](CloudflareCredentialsUpdate.md) |  | [optional] 
**Type** | [**CloudflareIntegrationType**](CloudflareIntegrationType.md) |  | 

## Methods

### NewCloudflareIntegrationUpdate

`func NewCloudflareIntegrationUpdate(type_ CloudflareIntegrationType, ) *CloudflareIntegrationUpdate`

NewCloudflareIntegrationUpdate instantiates a new CloudflareIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareIntegrationUpdateWithDefaults

`func NewCloudflareIntegrationUpdateWithDefaults() *CloudflareIntegrationUpdate`

NewCloudflareIntegrationUpdateWithDefaults instantiates a new CloudflareIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *CloudflareIntegrationUpdate) GetCredentials() CloudflareCredentialsUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *CloudflareIntegrationUpdate) GetCredentialsOk() (*CloudflareCredentialsUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *CloudflareIntegrationUpdate) SetCredentials(v CloudflareCredentialsUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *CloudflareIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *CloudflareIntegrationUpdate) GetType() CloudflareIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareIntegrationUpdate) GetTypeOk() (*CloudflareIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareIntegrationUpdate) SetType(v CloudflareIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


