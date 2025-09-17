# GCPServiceAccountUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PrivateKey** | Pointer to **string** | The &#x60;GCPServiceAccountUpdate&#x60; &#x60;private_key&#x60;. | [optional] 
**ServiceAccountEmail** | Pointer to **string** | The &#x60;GCPServiceAccountUpdate&#x60; &#x60;service_account_email&#x60;. | [optional] 
**Type** | [**GCPServiceAccountCredentialType**](GCPServiceAccountCredentialType.md) |  | 

## Methods

### NewGCPServiceAccountUpdate

`func NewGCPServiceAccountUpdate(type_ GCPServiceAccountCredentialType, ) *GCPServiceAccountUpdate`

NewGCPServiceAccountUpdate instantiates a new GCPServiceAccountUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPServiceAccountUpdateWithDefaults

`func NewGCPServiceAccountUpdateWithDefaults() *GCPServiceAccountUpdate`

NewGCPServiceAccountUpdateWithDefaults instantiates a new GCPServiceAccountUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrivateKey

`func (o *GCPServiceAccountUpdate) GetPrivateKey() string`

GetPrivateKey returns the PrivateKey field if non-nil, zero value otherwise.

### GetPrivateKeyOk

`func (o *GCPServiceAccountUpdate) GetPrivateKeyOk() (*string, bool)`

GetPrivateKeyOk returns a tuple with the PrivateKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateKey

`func (o *GCPServiceAccountUpdate) SetPrivateKey(v string)`

SetPrivateKey sets PrivateKey field to given value.

### HasPrivateKey

`func (o *GCPServiceAccountUpdate) HasPrivateKey() bool`

HasPrivateKey returns a boolean if a field has been set.

### GetServiceAccountEmail

`func (o *GCPServiceAccountUpdate) GetServiceAccountEmail() string`

GetServiceAccountEmail returns the ServiceAccountEmail field if non-nil, zero value otherwise.

### GetServiceAccountEmailOk

`func (o *GCPServiceAccountUpdate) GetServiceAccountEmailOk() (*string, bool)`

GetServiceAccountEmailOk returns a tuple with the ServiceAccountEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceAccountEmail

`func (o *GCPServiceAccountUpdate) SetServiceAccountEmail(v string)`

SetServiceAccountEmail sets ServiceAccountEmail field to given value.

### HasServiceAccountEmail

`func (o *GCPServiceAccountUpdate) HasServiceAccountEmail() bool`

HasServiceAccountEmail returns a boolean if a field has been set.

### GetType

`func (o *GCPServiceAccountUpdate) GetType() GCPServiceAccountCredentialType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPServiceAccountUpdate) GetTypeOk() (*GCPServiceAccountCredentialType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPServiceAccountUpdate) SetType(v GCPServiceAccountCredentialType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


