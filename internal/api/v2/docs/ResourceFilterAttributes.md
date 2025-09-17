# ResourceFilterAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | [**map[string]map[string][]string**](map.md) | A map of cloud provider names (e.g., \&quot;aws\&quot;, \&quot;gcp\&quot;, \&quot;azure\&quot;) to a map of account/resource IDs and their associated tag filters. | 
**Uuid** | Pointer to **string** | The UUID of the resource filter. | [optional] 

## Methods

### NewResourceFilterAttributes

`func NewResourceFilterAttributes(cloudProvider map[string]map[string][]string, ) *ResourceFilterAttributes`

NewResourceFilterAttributes instantiates a new ResourceFilterAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceFilterAttributesWithDefaults

`func NewResourceFilterAttributesWithDefaults() *ResourceFilterAttributes`

NewResourceFilterAttributesWithDefaults instantiates a new ResourceFilterAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *ResourceFilterAttributes) GetCloudProvider() map[string]map[string][]string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *ResourceFilterAttributes) GetCloudProviderOk() (*map[string]map[string][]string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *ResourceFilterAttributes) SetCloudProvider(v map[string]map[string][]string)`

SetCloudProvider sets CloudProvider field to given value.


### GetUuid

`func (o *ResourceFilterAttributes) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *ResourceFilterAttributes) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *ResourceFilterAttributes) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *ResourceFilterAttributes) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


