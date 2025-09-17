# GCPServiceAccount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PrivateKey** | **string** | The &#x60;GCPServiceAccount&#x60; &#x60;private_key&#x60;. | 
**ServiceAccountEmail** | **string** | The &#x60;GCPServiceAccount&#x60; &#x60;service_account_email&#x60;. | 
**Type** | [**GCPServiceAccountCredentialType**](GCPServiceAccountCredentialType.md) |  | 

## Methods

### NewGCPServiceAccount

`func NewGCPServiceAccount(privateKey string, serviceAccountEmail string, type_ GCPServiceAccountCredentialType, ) *GCPServiceAccount`

NewGCPServiceAccount instantiates a new GCPServiceAccount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPServiceAccountWithDefaults

`func NewGCPServiceAccountWithDefaults() *GCPServiceAccount`

NewGCPServiceAccountWithDefaults instantiates a new GCPServiceAccount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrivateKey

`func (o *GCPServiceAccount) GetPrivateKey() string`

GetPrivateKey returns the PrivateKey field if non-nil, zero value otherwise.

### GetPrivateKeyOk

`func (o *GCPServiceAccount) GetPrivateKeyOk() (*string, bool)`

GetPrivateKeyOk returns a tuple with the PrivateKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateKey

`func (o *GCPServiceAccount) SetPrivateKey(v string)`

SetPrivateKey sets PrivateKey field to given value.


### GetServiceAccountEmail

`func (o *GCPServiceAccount) GetServiceAccountEmail() string`

GetServiceAccountEmail returns the ServiceAccountEmail field if non-nil, zero value otherwise.

### GetServiceAccountEmailOk

`func (o *GCPServiceAccount) GetServiceAccountEmailOk() (*string, bool)`

GetServiceAccountEmailOk returns a tuple with the ServiceAccountEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceAccountEmail

`func (o *GCPServiceAccount) SetServiceAccountEmail(v string)`

SetServiceAccountEmail sets ServiceAccountEmail field to given value.


### GetType

`func (o *GCPServiceAccount) GetType() GCPServiceAccountCredentialType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPServiceAccount) GetTypeOk() (*GCPServiceAccountCredentialType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPServiceAccount) SetType(v GCPServiceAccountCredentialType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


