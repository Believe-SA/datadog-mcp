# GCPSTSDelegateAccount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**GCPSTSDelegateAccountAttributes**](GCPSTSDelegateAccountAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the delegate service account. | [optional] 
**Type** | Pointer to [**GCPSTSDelegateAccountType**](GCPSTSDelegateAccountType.md) |  | [optional] [default to GCP_STS_DELEGATE]

## Methods

### NewGCPSTSDelegateAccount

`func NewGCPSTSDelegateAccount() *GCPSTSDelegateAccount`

NewGCPSTSDelegateAccount instantiates a new GCPSTSDelegateAccount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPSTSDelegateAccountWithDefaults

`func NewGCPSTSDelegateAccountWithDefaults() *GCPSTSDelegateAccount`

NewGCPSTSDelegateAccountWithDefaults instantiates a new GCPSTSDelegateAccount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *GCPSTSDelegateAccount) GetAttributes() GCPSTSDelegateAccountAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *GCPSTSDelegateAccount) GetAttributesOk() (*GCPSTSDelegateAccountAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *GCPSTSDelegateAccount) SetAttributes(v GCPSTSDelegateAccountAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *GCPSTSDelegateAccount) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *GCPSTSDelegateAccount) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GCPSTSDelegateAccount) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GCPSTSDelegateAccount) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GCPSTSDelegateAccount) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *GCPSTSDelegateAccount) GetType() GCPSTSDelegateAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPSTSDelegateAccount) GetTypeOk() (*GCPSTSDelegateAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPSTSDelegateAccount) SetType(v GCPSTSDelegateAccountType)`

SetType sets Type field to given value.

### HasType

`func (o *GCPSTSDelegateAccount) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


