# CloudflareAccountResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**CloudflareAccountResponseAttributes**](CloudflareAccountResponseAttributes.md) |  | 
**Id** | **string** | The ID of the Cloudflare account, a hash of the account name. | 
**Type** | [**CloudflareAccountType**](CloudflareAccountType.md) |  | [default to CLOUDFLARE_ACCOUNTS]

## Methods

### NewCloudflareAccountResponseData

`func NewCloudflareAccountResponseData(attributes CloudflareAccountResponseAttributes, id string, type_ CloudflareAccountType, ) *CloudflareAccountResponseData`

NewCloudflareAccountResponseData instantiates a new CloudflareAccountResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareAccountResponseDataWithDefaults

`func NewCloudflareAccountResponseDataWithDefaults() *CloudflareAccountResponseData`

NewCloudflareAccountResponseDataWithDefaults instantiates a new CloudflareAccountResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CloudflareAccountResponseData) GetAttributes() CloudflareAccountResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CloudflareAccountResponseData) GetAttributesOk() (*CloudflareAccountResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CloudflareAccountResponseData) SetAttributes(v CloudflareAccountResponseAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *CloudflareAccountResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CloudflareAccountResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CloudflareAccountResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *CloudflareAccountResponseData) GetType() CloudflareAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareAccountResponseData) GetTypeOk() (*CloudflareAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareAccountResponseData) SetType(v CloudflareAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


