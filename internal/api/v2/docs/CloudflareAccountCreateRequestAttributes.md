# CloudflareAccountCreateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | **string** | The API key (or token) for the Cloudflare account. | 
**Email** | Pointer to **string** | The email associated with the Cloudflare account. If an API key is provided (and not a token), this field is also required. | [optional] 
**Name** | **string** | The name of the Cloudflare account. | 
**Resources** | Pointer to **[]string** | An allowlist of resources to restrict pulling metrics for including &#x60;&#39;web&#39;, &#39;dns&#39;, &#39;lb&#39; (load balancer), &#39;worker&#39;&#x60;. | [optional] 
**Zones** | Pointer to **[]string** | An allowlist of zones to restrict pulling metrics for. | [optional] 

## Methods

### NewCloudflareAccountCreateRequestAttributes

`func NewCloudflareAccountCreateRequestAttributes(apiKey string, name string, ) *CloudflareAccountCreateRequestAttributes`

NewCloudflareAccountCreateRequestAttributes instantiates a new CloudflareAccountCreateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareAccountCreateRequestAttributesWithDefaults

`func NewCloudflareAccountCreateRequestAttributesWithDefaults() *CloudflareAccountCreateRequestAttributes`

NewCloudflareAccountCreateRequestAttributesWithDefaults instantiates a new CloudflareAccountCreateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *CloudflareAccountCreateRequestAttributes) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *CloudflareAccountCreateRequestAttributes) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *CloudflareAccountCreateRequestAttributes) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetEmail

`func (o *CloudflareAccountCreateRequestAttributes) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *CloudflareAccountCreateRequestAttributes) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *CloudflareAccountCreateRequestAttributes) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *CloudflareAccountCreateRequestAttributes) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetName

`func (o *CloudflareAccountCreateRequestAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloudflareAccountCreateRequestAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloudflareAccountCreateRequestAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetResources

`func (o *CloudflareAccountCreateRequestAttributes) GetResources() []string`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *CloudflareAccountCreateRequestAttributes) GetResourcesOk() (*[]string, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *CloudflareAccountCreateRequestAttributes) SetResources(v []string)`

SetResources sets Resources field to given value.

### HasResources

`func (o *CloudflareAccountCreateRequestAttributes) HasResources() bool`

HasResources returns a boolean if a field has been set.

### GetZones

`func (o *CloudflareAccountCreateRequestAttributes) GetZones() []string`

GetZones returns the Zones field if non-nil, zero value otherwise.

### GetZonesOk

`func (o *CloudflareAccountCreateRequestAttributes) GetZonesOk() (*[]string, bool)`

GetZonesOk returns a tuple with the Zones field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZones

`func (o *CloudflareAccountCreateRequestAttributes) SetZones(v []string)`

SetZones sets Zones field to given value.

### HasZones

`func (o *CloudflareAccountCreateRequestAttributes) HasZones() bool`

HasZones returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


