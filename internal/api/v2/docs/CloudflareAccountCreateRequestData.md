# CloudflareAccountCreateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**CloudflareAccountCreateRequestAttributes**](CloudflareAccountCreateRequestAttributes.md) |  | 
**Type** | [**CloudflareAccountType**](CloudflareAccountType.md) |  | [default to CLOUDFLARE_ACCOUNTS]

## Methods

### NewCloudflareAccountCreateRequestData

`func NewCloudflareAccountCreateRequestData(attributes CloudflareAccountCreateRequestAttributes, type_ CloudflareAccountType, ) *CloudflareAccountCreateRequestData`

NewCloudflareAccountCreateRequestData instantiates a new CloudflareAccountCreateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareAccountCreateRequestDataWithDefaults

`func NewCloudflareAccountCreateRequestDataWithDefaults() *CloudflareAccountCreateRequestData`

NewCloudflareAccountCreateRequestDataWithDefaults instantiates a new CloudflareAccountCreateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CloudflareAccountCreateRequestData) GetAttributes() CloudflareAccountCreateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CloudflareAccountCreateRequestData) GetAttributesOk() (*CloudflareAccountCreateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CloudflareAccountCreateRequestData) SetAttributes(v CloudflareAccountCreateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *CloudflareAccountCreateRequestData) GetType() CloudflareAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareAccountCreateRequestData) GetTypeOk() (*CloudflareAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareAccountCreateRequestData) SetType(v CloudflareAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


