# CircleCIIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**CircleCIAPIKey**](CircleCIAPIKey.md) |  | 
**Type** | [**CircleCIIntegrationType**](CircleCIIntegrationType.md) |  | 

## Methods

### NewCircleCIIntegration

`func NewCircleCIIntegration(credentials CircleCIAPIKey, type_ CircleCIIntegrationType, ) *CircleCIIntegration`

NewCircleCIIntegration instantiates a new CircleCIIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCircleCIIntegrationWithDefaults

`func NewCircleCIIntegrationWithDefaults() *CircleCIIntegration`

NewCircleCIIntegrationWithDefaults instantiates a new CircleCIIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *CircleCIIntegration) GetCredentials() CircleCIAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *CircleCIIntegration) GetCredentialsOk() (*CircleCIAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *CircleCIIntegration) SetCredentials(v CircleCIAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *CircleCIIntegration) GetType() CircleCIIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CircleCIIntegration) GetTypeOk() (*CircleCIIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CircleCIIntegration) SetType(v CircleCIIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


