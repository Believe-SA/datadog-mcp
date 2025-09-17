# GCPSTSServiceAccountData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**GCPSTSServiceAccountAttributes**](GCPSTSServiceAccountAttributes.md) |  | [optional] 
**Type** | Pointer to [**GCPServiceAccountType**](GCPServiceAccountType.md) |  | [optional] [default to GCP_SERVICE_ACCOUNT]

## Methods

### NewGCPSTSServiceAccountData

`func NewGCPSTSServiceAccountData() *GCPSTSServiceAccountData`

NewGCPSTSServiceAccountData instantiates a new GCPSTSServiceAccountData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPSTSServiceAccountDataWithDefaults

`func NewGCPSTSServiceAccountDataWithDefaults() *GCPSTSServiceAccountData`

NewGCPSTSServiceAccountDataWithDefaults instantiates a new GCPSTSServiceAccountData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *GCPSTSServiceAccountData) GetAttributes() GCPSTSServiceAccountAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *GCPSTSServiceAccountData) GetAttributesOk() (*GCPSTSServiceAccountAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *GCPSTSServiceAccountData) SetAttributes(v GCPSTSServiceAccountAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *GCPSTSServiceAccountData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *GCPSTSServiceAccountData) GetType() GCPServiceAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPSTSServiceAccountData) GetTypeOk() (*GCPServiceAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPSTSServiceAccountData) SetType(v GCPServiceAccountType)`

SetType sets Type field to given value.

### HasType

`func (o *GCPSTSServiceAccountData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


