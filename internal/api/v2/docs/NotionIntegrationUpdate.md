# NotionIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**NotionAPIKeyUpdate**](NotionAPIKeyUpdate.md) |  | [optional] 
**Type** | [**NotionIntegrationType**](NotionIntegrationType.md) |  | 

## Methods

### NewNotionIntegrationUpdate

`func NewNotionIntegrationUpdate(type_ NotionIntegrationType, ) *NotionIntegrationUpdate`

NewNotionIntegrationUpdate instantiates a new NotionIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotionIntegrationUpdateWithDefaults

`func NewNotionIntegrationUpdateWithDefaults() *NotionIntegrationUpdate`

NewNotionIntegrationUpdateWithDefaults instantiates a new NotionIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *NotionIntegrationUpdate) GetCredentials() NotionAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *NotionIntegrationUpdate) GetCredentialsOk() (*NotionAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *NotionIntegrationUpdate) SetCredentials(v NotionAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *NotionIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *NotionIntegrationUpdate) GetType() NotionIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *NotionIntegrationUpdate) GetTypeOk() (*NotionIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *NotionIntegrationUpdate) SetType(v NotionIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


