# AWSIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**AWSAssumeRole**](AWSAssumeRole.md) |  | 
**Type** | [**AWSIntegrationType**](AWSIntegrationType.md) |  | 

## Methods

### NewAWSIntegration

`func NewAWSIntegration(credentials AWSAssumeRole, type_ AWSIntegrationType, ) *AWSIntegration`

NewAWSIntegration instantiates a new AWSIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSIntegrationWithDefaults

`func NewAWSIntegrationWithDefaults() *AWSIntegration`

NewAWSIntegrationWithDefaults instantiates a new AWSIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *AWSIntegration) GetCredentials() AWSAssumeRole`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *AWSIntegration) GetCredentialsOk() (*AWSAssumeRole, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *AWSIntegration) SetCredentials(v AWSAssumeRole)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *AWSIntegration) GetType() AWSIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSIntegration) GetTypeOk() (*AWSIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSIntegration) SetType(v AWSIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


