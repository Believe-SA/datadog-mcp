# CloudflareAccountResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to **string** | The email associated with the Cloudflare account. | [optional] 
**Name** | **string** | The name of the Cloudflare account. | 
**Resources** | Pointer to **[]string** | An allowlist of resources, such as &#x60;web&#x60;, &#x60;dns&#x60;, &#x60;lb&#x60; (load balancer), &#x60;worker&#x60;, that restricts pulling metrics from those resources. | [optional] 
**Zones** | Pointer to **[]string** | An allowlist of zones to restrict pulling metrics for. | [optional] 

## Methods

### NewCloudflareAccountResponseAttributes

`func NewCloudflareAccountResponseAttributes(name string, ) *CloudflareAccountResponseAttributes`

NewCloudflareAccountResponseAttributes instantiates a new CloudflareAccountResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareAccountResponseAttributesWithDefaults

`func NewCloudflareAccountResponseAttributesWithDefaults() *CloudflareAccountResponseAttributes`

NewCloudflareAccountResponseAttributesWithDefaults instantiates a new CloudflareAccountResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *CloudflareAccountResponseAttributes) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *CloudflareAccountResponseAttributes) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *CloudflareAccountResponseAttributes) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *CloudflareAccountResponseAttributes) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetName

`func (o *CloudflareAccountResponseAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloudflareAccountResponseAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloudflareAccountResponseAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetResources

`func (o *CloudflareAccountResponseAttributes) GetResources() []string`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *CloudflareAccountResponseAttributes) GetResourcesOk() (*[]string, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *CloudflareAccountResponseAttributes) SetResources(v []string)`

SetResources sets Resources field to given value.

### HasResources

`func (o *CloudflareAccountResponseAttributes) HasResources() bool`

HasResources returns a boolean if a field has been set.

### GetZones

`func (o *CloudflareAccountResponseAttributes) GetZones() []string`

GetZones returns the Zones field if non-nil, zero value otherwise.

### GetZonesOk

`func (o *CloudflareAccountResponseAttributes) GetZonesOk() (*[]string, bool)`

GetZonesOk returns a tuple with the Zones field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZones

`func (o *CloudflareAccountResponseAttributes) SetZones(v []string)`

SetZones sets Zones field to given value.

### HasZones

`func (o *CloudflareAccountResponseAttributes) HasZones() bool`

HasZones returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


