# GCPSTSServiceAccountUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**GCPSTSServiceAccountAttributes**](GCPSTSServiceAccountAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Your service account&#39;s unique ID. | [optional] 
**Type** | Pointer to [**GCPServiceAccountType**](GCPServiceAccountType.md) |  | [optional] [default to GCP_SERVICE_ACCOUNT]

## Methods

### NewGCPSTSServiceAccountUpdateRequestData

`func NewGCPSTSServiceAccountUpdateRequestData() *GCPSTSServiceAccountUpdateRequestData`

NewGCPSTSServiceAccountUpdateRequestData instantiates a new GCPSTSServiceAccountUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPSTSServiceAccountUpdateRequestDataWithDefaults

`func NewGCPSTSServiceAccountUpdateRequestDataWithDefaults() *GCPSTSServiceAccountUpdateRequestData`

NewGCPSTSServiceAccountUpdateRequestDataWithDefaults instantiates a new GCPSTSServiceAccountUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *GCPSTSServiceAccountUpdateRequestData) GetAttributes() GCPSTSServiceAccountAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *GCPSTSServiceAccountUpdateRequestData) GetAttributesOk() (*GCPSTSServiceAccountAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *GCPSTSServiceAccountUpdateRequestData) SetAttributes(v GCPSTSServiceAccountAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *GCPSTSServiceAccountUpdateRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *GCPSTSServiceAccountUpdateRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GCPSTSServiceAccountUpdateRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GCPSTSServiceAccountUpdateRequestData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GCPSTSServiceAccountUpdateRequestData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *GCPSTSServiceAccountUpdateRequestData) GetType() GCPServiceAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPSTSServiceAccountUpdateRequestData) GetTypeOk() (*GCPServiceAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPSTSServiceAccountUpdateRequestData) SetType(v GCPServiceAccountType)`

SetType sets Type field to given value.

### HasType

`func (o *GCPSTSServiceAccountUpdateRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


