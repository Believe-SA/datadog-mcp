# CloudflareIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**CloudflareCredentials**](CloudflareCredentials.md) |  | 
**Type** | [**CloudflareIntegrationType**](CloudflareIntegrationType.md) |  | 

## Methods

### NewCloudflareIntegration

`func NewCloudflareIntegration(credentials CloudflareCredentials, type_ CloudflareIntegrationType, ) *CloudflareIntegration`

NewCloudflareIntegration instantiates a new CloudflareIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareIntegrationWithDefaults

`func NewCloudflareIntegrationWithDefaults() *CloudflareIntegration`

NewCloudflareIntegrationWithDefaults instantiates a new CloudflareIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *CloudflareIntegration) GetCredentials() CloudflareCredentials`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *CloudflareIntegration) GetCredentialsOk() (*CloudflareCredentials, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *CloudflareIntegration) SetCredentials(v CloudflareCredentials)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *CloudflareIntegration) GetType() CloudflareIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareIntegration) GetTypeOk() (*CloudflareIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareIntegration) SetType(v CloudflareIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


