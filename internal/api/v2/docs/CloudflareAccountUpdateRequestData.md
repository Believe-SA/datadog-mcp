# CloudflareAccountUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CloudflareAccountUpdateRequestAttributes**](CloudflareAccountUpdateRequestAttributes.md) |  | [optional] 
**Type** | Pointer to [**CloudflareAccountType**](CloudflareAccountType.md) |  | [optional] [default to CLOUDFLARE_ACCOUNTS]

## Methods

### NewCloudflareAccountUpdateRequestData

`func NewCloudflareAccountUpdateRequestData() *CloudflareAccountUpdateRequestData`

NewCloudflareAccountUpdateRequestData instantiates a new CloudflareAccountUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareAccountUpdateRequestDataWithDefaults

`func NewCloudflareAccountUpdateRequestDataWithDefaults() *CloudflareAccountUpdateRequestData`

NewCloudflareAccountUpdateRequestDataWithDefaults instantiates a new CloudflareAccountUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CloudflareAccountUpdateRequestData) GetAttributes() CloudflareAccountUpdateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CloudflareAccountUpdateRequestData) GetAttributesOk() (*CloudflareAccountUpdateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CloudflareAccountUpdateRequestData) SetAttributes(v CloudflareAccountUpdateRequestAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CloudflareAccountUpdateRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *CloudflareAccountUpdateRequestData) GetType() CloudflareAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareAccountUpdateRequestData) GetTypeOk() (*CloudflareAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareAccountUpdateRequestData) SetType(v CloudflareAccountType)`

SetType sets Type field to given value.

### HasType

`func (o *CloudflareAccountUpdateRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


