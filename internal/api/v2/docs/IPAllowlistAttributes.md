# IPAllowlistAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Whether the IP allowlist logic is enabled or not. | [optional] 
**Entries** | Pointer to [**[]IPAllowlistEntry**](IPAllowlistEntry.md) | Array of entries in the IP allowlist. | [optional] 

## Methods

### NewIPAllowlistAttributes

`func NewIPAllowlistAttributes() *IPAllowlistAttributes`

NewIPAllowlistAttributes instantiates a new IPAllowlistAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAllowlistAttributesWithDefaults

`func NewIPAllowlistAttributesWithDefaults() *IPAllowlistAttributes`

NewIPAllowlistAttributesWithDefaults instantiates a new IPAllowlistAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *IPAllowlistAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *IPAllowlistAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *IPAllowlistAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *IPAllowlistAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetEntries

`func (o *IPAllowlistAttributes) GetEntries() []IPAllowlistEntry`

GetEntries returns the Entries field if non-nil, zero value otherwise.

### GetEntriesOk

`func (o *IPAllowlistAttributes) GetEntriesOk() (*[]IPAllowlistEntry, bool)`

GetEntriesOk returns a tuple with the Entries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntries

`func (o *IPAllowlistAttributes) SetEntries(v []IPAllowlistEntry)`

SetEntries sets Entries field to given value.

### HasEntries

`func (o *IPAllowlistAttributes) HasEntries() bool`

HasEntries returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


