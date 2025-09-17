# NotionIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**NotionAPIKey**](NotionAPIKey.md) |  | 
**Type** | [**NotionIntegrationType**](NotionIntegrationType.md) |  | 

## Methods

### NewNotionIntegration

`func NewNotionIntegration(credentials NotionAPIKey, type_ NotionIntegrationType, ) *NotionIntegration`

NewNotionIntegration instantiates a new NotionIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotionIntegrationWithDefaults

`func NewNotionIntegrationWithDefaults() *NotionIntegration`

NewNotionIntegrationWithDefaults instantiates a new NotionIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *NotionIntegration) GetCredentials() NotionAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *NotionIntegration) GetCredentialsOk() (*NotionAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *NotionIntegration) SetCredentials(v NotionAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *NotionIntegration) GetType() NotionIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *NotionIntegration) GetTypeOk() (*NotionIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *NotionIntegration) SetType(v NotionIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


