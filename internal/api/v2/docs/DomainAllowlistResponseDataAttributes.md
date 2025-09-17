# DomainAllowlistResponseDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Domains** | Pointer to **[]string** | The list of domains in the email domain allowlist. | [optional] 
**Enabled** | Pointer to **bool** | Whether the email domain allowlist is enabled for the org. | [optional] 

## Methods

### NewDomainAllowlistResponseDataAttributes

`func NewDomainAllowlistResponseDataAttributes() *DomainAllowlistResponseDataAttributes`

NewDomainAllowlistResponseDataAttributes instantiates a new DomainAllowlistResponseDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainAllowlistResponseDataAttributesWithDefaults

`func NewDomainAllowlistResponseDataAttributesWithDefaults() *DomainAllowlistResponseDataAttributes`

NewDomainAllowlistResponseDataAttributesWithDefaults instantiates a new DomainAllowlistResponseDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDomains

`func (o *DomainAllowlistResponseDataAttributes) GetDomains() []string`

GetDomains returns the Domains field if non-nil, zero value otherwise.

### GetDomainsOk

`func (o *DomainAllowlistResponseDataAttributes) GetDomainsOk() (*[]string, bool)`

GetDomainsOk returns a tuple with the Domains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomains

`func (o *DomainAllowlistResponseDataAttributes) SetDomains(v []string)`

SetDomains sets Domains field to given value.

### HasDomains

`func (o *DomainAllowlistResponseDataAttributes) HasDomains() bool`

HasDomains returns a boolean if a field has been set.

### GetEnabled

`func (o *DomainAllowlistResponseDataAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *DomainAllowlistResponseDataAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *DomainAllowlistResponseDataAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *DomainAllowlistResponseDataAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


