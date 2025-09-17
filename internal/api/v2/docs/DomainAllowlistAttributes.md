# DomainAllowlistAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Domains** | Pointer to **[]string** | The list of domains in the email domain allowlist. | [optional] 
**Enabled** | Pointer to **bool** | Whether the email domain allowlist is enabled for the org. | [optional] 

## Methods

### NewDomainAllowlistAttributes

`func NewDomainAllowlistAttributes() *DomainAllowlistAttributes`

NewDomainAllowlistAttributes instantiates a new DomainAllowlistAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainAllowlistAttributesWithDefaults

`func NewDomainAllowlistAttributesWithDefaults() *DomainAllowlistAttributes`

NewDomainAllowlistAttributesWithDefaults instantiates a new DomainAllowlistAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDomains

`func (o *DomainAllowlistAttributes) GetDomains() []string`

GetDomains returns the Domains field if non-nil, zero value otherwise.

### GetDomainsOk

`func (o *DomainAllowlistAttributes) GetDomainsOk() (*[]string, bool)`

GetDomainsOk returns a tuple with the Domains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomains

`func (o *DomainAllowlistAttributes) SetDomains(v []string)`

SetDomains sets Domains field to given value.

### HasDomains

`func (o *DomainAllowlistAttributes) HasDomains() bool`

HasDomains returns a boolean if a field has been set.

### GetEnabled

`func (o *DomainAllowlistAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *DomainAllowlistAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *DomainAllowlistAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *DomainAllowlistAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


