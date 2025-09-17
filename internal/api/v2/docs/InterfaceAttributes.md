# InterfaceAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Alias** | Pointer to **string** | The interface alias | [optional] 
**Description** | Pointer to **string** | The interface description | [optional] 
**Index** | Pointer to **int64** | The interface index | [optional] 
**IpAddresses** | Pointer to **[]string** | The interface IP addresses | [optional] 
**MacAddress** | Pointer to **string** | The interface MAC address | [optional] 
**Name** | Pointer to **string** | The interface name | [optional] 
**Status** | Pointer to [**InterfaceAttributesStatus**](InterfaceAttributesStatus.md) |  | [optional] 

## Methods

### NewInterfaceAttributes

`func NewInterfaceAttributes() *InterfaceAttributes`

NewInterfaceAttributes instantiates a new InterfaceAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInterfaceAttributesWithDefaults

`func NewInterfaceAttributesWithDefaults() *InterfaceAttributes`

NewInterfaceAttributesWithDefaults instantiates a new InterfaceAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlias

`func (o *InterfaceAttributes) GetAlias() string`

GetAlias returns the Alias field if non-nil, zero value otherwise.

### GetAliasOk

`func (o *InterfaceAttributes) GetAliasOk() (*string, bool)`

GetAliasOk returns a tuple with the Alias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlias

`func (o *InterfaceAttributes) SetAlias(v string)`

SetAlias sets Alias field to given value.

### HasAlias

`func (o *InterfaceAttributes) HasAlias() bool`

HasAlias returns a boolean if a field has been set.

### GetDescription

`func (o *InterfaceAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *InterfaceAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *InterfaceAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *InterfaceAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIndex

`func (o *InterfaceAttributes) GetIndex() int64`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *InterfaceAttributes) GetIndexOk() (*int64, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *InterfaceAttributes) SetIndex(v int64)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *InterfaceAttributes) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetIpAddresses

`func (o *InterfaceAttributes) GetIpAddresses() []string`

GetIpAddresses returns the IpAddresses field if non-nil, zero value otherwise.

### GetIpAddressesOk

`func (o *InterfaceAttributes) GetIpAddressesOk() (*[]string, bool)`

GetIpAddressesOk returns a tuple with the IpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddresses

`func (o *InterfaceAttributes) SetIpAddresses(v []string)`

SetIpAddresses sets IpAddresses field to given value.

### HasIpAddresses

`func (o *InterfaceAttributes) HasIpAddresses() bool`

HasIpAddresses returns a boolean if a field has been set.

### GetMacAddress

`func (o *InterfaceAttributes) GetMacAddress() string`

GetMacAddress returns the MacAddress field if non-nil, zero value otherwise.

### GetMacAddressOk

`func (o *InterfaceAttributes) GetMacAddressOk() (*string, bool)`

GetMacAddressOk returns a tuple with the MacAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacAddress

`func (o *InterfaceAttributes) SetMacAddress(v string)`

SetMacAddress sets MacAddress field to given value.

### HasMacAddress

`func (o *InterfaceAttributes) HasMacAddress() bool`

HasMacAddress returns a boolean if a field has been set.

### GetName

`func (o *InterfaceAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *InterfaceAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *InterfaceAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *InterfaceAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStatus

`func (o *InterfaceAttributes) GetStatus() InterfaceAttributesStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *InterfaceAttributes) GetStatusOk() (*InterfaceAttributesStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *InterfaceAttributes) SetStatus(v InterfaceAttributesStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *InterfaceAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


