# LaunchDarklyIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**LaunchDarklyAPIKey**](LaunchDarklyAPIKey.md) |  | 
**Type** | [**LaunchDarklyIntegrationType**](LaunchDarklyIntegrationType.md) |  | 

## Methods

### NewLaunchDarklyIntegration

`func NewLaunchDarklyIntegration(credentials LaunchDarklyAPIKey, type_ LaunchDarklyIntegrationType, ) *LaunchDarklyIntegration`

NewLaunchDarklyIntegration instantiates a new LaunchDarklyIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLaunchDarklyIntegrationWithDefaults

`func NewLaunchDarklyIntegrationWithDefaults() *LaunchDarklyIntegration`

NewLaunchDarklyIntegrationWithDefaults instantiates a new LaunchDarklyIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *LaunchDarklyIntegration) GetCredentials() LaunchDarklyAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *LaunchDarklyIntegration) GetCredentialsOk() (*LaunchDarklyAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *LaunchDarklyIntegration) SetCredentials(v LaunchDarklyAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *LaunchDarklyIntegration) GetType() LaunchDarklyIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LaunchDarklyIntegration) GetTypeOk() (*LaunchDarklyIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LaunchDarklyIntegration) SetType(v LaunchDarklyIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


