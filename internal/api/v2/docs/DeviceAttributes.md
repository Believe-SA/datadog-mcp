# DeviceAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | The device description | [optional] 
**DeviceType** | Pointer to **string** | The device type | [optional] 
**Integration** | Pointer to **string** | The device integration | [optional] 
**InterfaceStatuses** | Pointer to [**DeviceAttributesInterfaceStatuses**](DeviceAttributesInterfaceStatuses.md) |  | [optional] 
**IpAddress** | Pointer to **string** | The device IP address | [optional] 
**Location** | Pointer to **string** | The device location | [optional] 
**Model** | Pointer to **string** | The device model | [optional] 
**Name** | Pointer to **string** | The device name | [optional] 
**OsHostname** | Pointer to **string** | The device OS hostname | [optional] 
**OsName** | Pointer to **string** | The device OS name | [optional] 
**OsVersion** | Pointer to **string** | The device OS version | [optional] 
**PingStatus** | Pointer to **string** | The device ping status | [optional] 
**ProductName** | Pointer to **string** | The device product name | [optional] 
**SerialNumber** | Pointer to **string** | The device serial number | [optional] 
**Status** | Pointer to **string** | The device SNMP status | [optional] 
**Subnet** | Pointer to **string** | The device subnet | [optional] 
**SysObjectId** | Pointer to **string** | The device &#x60;sys_object_id&#x60; | [optional] 
**Tags** | Pointer to **[]string** | The list of device tags | [optional] 
**Vendor** | Pointer to **string** | The device vendor | [optional] 
**Version** | Pointer to **string** | The device version | [optional] 

## Methods

### NewDeviceAttributes

`func NewDeviceAttributes() *DeviceAttributes`

NewDeviceAttributes instantiates a new DeviceAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceAttributesWithDefaults

`func NewDeviceAttributesWithDefaults() *DeviceAttributes`

NewDeviceAttributesWithDefaults instantiates a new DeviceAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *DeviceAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DeviceAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DeviceAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DeviceAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDeviceType

`func (o *DeviceAttributes) GetDeviceType() string`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *DeviceAttributes) GetDeviceTypeOk() (*string, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *DeviceAttributes) SetDeviceType(v string)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *DeviceAttributes) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### GetIntegration

`func (o *DeviceAttributes) GetIntegration() string`

GetIntegration returns the Integration field if non-nil, zero value otherwise.

### GetIntegrationOk

`func (o *DeviceAttributes) GetIntegrationOk() (*string, bool)`

GetIntegrationOk returns a tuple with the Integration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegration

`func (o *DeviceAttributes) SetIntegration(v string)`

SetIntegration sets Integration field to given value.

### HasIntegration

`func (o *DeviceAttributes) HasIntegration() bool`

HasIntegration returns a boolean if a field has been set.

### GetInterfaceStatuses

`func (o *DeviceAttributes) GetInterfaceStatuses() DeviceAttributesInterfaceStatuses`

GetInterfaceStatuses returns the InterfaceStatuses field if non-nil, zero value otherwise.

### GetInterfaceStatusesOk

`func (o *DeviceAttributes) GetInterfaceStatusesOk() (*DeviceAttributesInterfaceStatuses, bool)`

GetInterfaceStatusesOk returns a tuple with the InterfaceStatuses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceStatuses

`func (o *DeviceAttributes) SetInterfaceStatuses(v DeviceAttributesInterfaceStatuses)`

SetInterfaceStatuses sets InterfaceStatuses field to given value.

### HasInterfaceStatuses

`func (o *DeviceAttributes) HasInterfaceStatuses() bool`

HasInterfaceStatuses returns a boolean if a field has been set.

### GetIpAddress

`func (o *DeviceAttributes) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *DeviceAttributes) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *DeviceAttributes) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *DeviceAttributes) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.

### GetLocation

`func (o *DeviceAttributes) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *DeviceAttributes) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *DeviceAttributes) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *DeviceAttributes) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetModel

`func (o *DeviceAttributes) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *DeviceAttributes) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *DeviceAttributes) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *DeviceAttributes) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetName

`func (o *DeviceAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DeviceAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DeviceAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DeviceAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOsHostname

`func (o *DeviceAttributes) GetOsHostname() string`

GetOsHostname returns the OsHostname field if non-nil, zero value otherwise.

### GetOsHostnameOk

`func (o *DeviceAttributes) GetOsHostnameOk() (*string, bool)`

GetOsHostnameOk returns a tuple with the OsHostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsHostname

`func (o *DeviceAttributes) SetOsHostname(v string)`

SetOsHostname sets OsHostname field to given value.

### HasOsHostname

`func (o *DeviceAttributes) HasOsHostname() bool`

HasOsHostname returns a boolean if a field has been set.

### GetOsName

`func (o *DeviceAttributes) GetOsName() string`

GetOsName returns the OsName field if non-nil, zero value otherwise.

### GetOsNameOk

`func (o *DeviceAttributes) GetOsNameOk() (*string, bool)`

GetOsNameOk returns a tuple with the OsName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsName

`func (o *DeviceAttributes) SetOsName(v string)`

SetOsName sets OsName field to given value.

### HasOsName

`func (o *DeviceAttributes) HasOsName() bool`

HasOsName returns a boolean if a field has been set.

### GetOsVersion

`func (o *DeviceAttributes) GetOsVersion() string`

GetOsVersion returns the OsVersion field if non-nil, zero value otherwise.

### GetOsVersionOk

`func (o *DeviceAttributes) GetOsVersionOk() (*string, bool)`

GetOsVersionOk returns a tuple with the OsVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsVersion

`func (o *DeviceAttributes) SetOsVersion(v string)`

SetOsVersion sets OsVersion field to given value.

### HasOsVersion

`func (o *DeviceAttributes) HasOsVersion() bool`

HasOsVersion returns a boolean if a field has been set.

### GetPingStatus

`func (o *DeviceAttributes) GetPingStatus() string`

GetPingStatus returns the PingStatus field if non-nil, zero value otherwise.

### GetPingStatusOk

`func (o *DeviceAttributes) GetPingStatusOk() (*string, bool)`

GetPingStatusOk returns a tuple with the PingStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPingStatus

`func (o *DeviceAttributes) SetPingStatus(v string)`

SetPingStatus sets PingStatus field to given value.

### HasPingStatus

`func (o *DeviceAttributes) HasPingStatus() bool`

HasPingStatus returns a boolean if a field has been set.

### GetProductName

`func (o *DeviceAttributes) GetProductName() string`

GetProductName returns the ProductName field if non-nil, zero value otherwise.

### GetProductNameOk

`func (o *DeviceAttributes) GetProductNameOk() (*string, bool)`

GetProductNameOk returns a tuple with the ProductName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductName

`func (o *DeviceAttributes) SetProductName(v string)`

SetProductName sets ProductName field to given value.

### HasProductName

`func (o *DeviceAttributes) HasProductName() bool`

HasProductName returns a boolean if a field has been set.

### GetSerialNumber

`func (o *DeviceAttributes) GetSerialNumber() string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *DeviceAttributes) GetSerialNumberOk() (*string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *DeviceAttributes) SetSerialNumber(v string)`

SetSerialNumber sets SerialNumber field to given value.

### HasSerialNumber

`func (o *DeviceAttributes) HasSerialNumber() bool`

HasSerialNumber returns a boolean if a field has been set.

### GetStatus

`func (o *DeviceAttributes) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DeviceAttributes) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DeviceAttributes) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DeviceAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSubnet

`func (o *DeviceAttributes) GetSubnet() string`

GetSubnet returns the Subnet field if non-nil, zero value otherwise.

### GetSubnetOk

`func (o *DeviceAttributes) GetSubnetOk() (*string, bool)`

GetSubnetOk returns a tuple with the Subnet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubnet

`func (o *DeviceAttributes) SetSubnet(v string)`

SetSubnet sets Subnet field to given value.

### HasSubnet

`func (o *DeviceAttributes) HasSubnet() bool`

HasSubnet returns a boolean if a field has been set.

### GetSysObjectId

`func (o *DeviceAttributes) GetSysObjectId() string`

GetSysObjectId returns the SysObjectId field if non-nil, zero value otherwise.

### GetSysObjectIdOk

`func (o *DeviceAttributes) GetSysObjectIdOk() (*string, bool)`

GetSysObjectIdOk returns a tuple with the SysObjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSysObjectId

`func (o *DeviceAttributes) SetSysObjectId(v string)`

SetSysObjectId sets SysObjectId field to given value.

### HasSysObjectId

`func (o *DeviceAttributes) HasSysObjectId() bool`

HasSysObjectId returns a boolean if a field has been set.

### GetTags

`func (o *DeviceAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *DeviceAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *DeviceAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *DeviceAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetVendor

`func (o *DeviceAttributes) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *DeviceAttributes) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *DeviceAttributes) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *DeviceAttributes) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### GetVersion

`func (o *DeviceAttributes) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *DeviceAttributes) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *DeviceAttributes) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *DeviceAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


