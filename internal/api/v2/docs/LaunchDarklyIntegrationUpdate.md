# LaunchDarklyIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**LaunchDarklyAPIKeyUpdate**](LaunchDarklyAPIKeyUpdate.md) |  | [optional] 
**Type** | [**LaunchDarklyIntegrationType**](LaunchDarklyIntegrationType.md) |  | 

## Methods

### NewLaunchDarklyIntegrationUpdate

`func NewLaunchDarklyIntegrationUpdate(type_ LaunchDarklyIntegrationType, ) *LaunchDarklyIntegrationUpdate`

NewLaunchDarklyIntegrationUpdate instantiates a new LaunchDarklyIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLaunchDarklyIntegrationUpdateWithDefaults

`func NewLaunchDarklyIntegrationUpdateWithDefaults() *LaunchDarklyIntegrationUpdate`

NewLaunchDarklyIntegrationUpdateWithDefaults instantiates a new LaunchDarklyIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *LaunchDarklyIntegrationUpdate) GetCredentials() LaunchDarklyAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *LaunchDarklyIntegrationUpdate) GetCredentialsOk() (*LaunchDarklyAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *LaunchDarklyIntegrationUpdate) SetCredentials(v LaunchDarklyAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *LaunchDarklyIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *LaunchDarklyIntegrationUpdate) GetType() LaunchDarklyIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LaunchDarklyIntegrationUpdate) GetTypeOk() (*LaunchDarklyIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LaunchDarklyIntegrationUpdate) SetType(v LaunchDarklyIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


