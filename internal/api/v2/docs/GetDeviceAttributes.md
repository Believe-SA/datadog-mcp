# GetDeviceAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | A description of the device. | [optional] 
**DeviceType** | Pointer to **string** | The type of the device. | [optional] 
**Integration** | Pointer to **string** | The integration of the device. | [optional] 
**IpAddress** | Pointer to **string** | The IP address of the device. | [optional] 
**Location** | Pointer to **string** | The location of the device. | [optional] 
**Model** | Pointer to **string** | The model of the device. | [optional] 
**Name** | Pointer to **string** | The name of the device. | [optional] 
**OsHostname** | Pointer to **string** | The operating system hostname of the device. | [optional] 
**OsName** | Pointer to **string** | The operating system name of the device. | [optional] 
**OsVersion** | Pointer to **string** | The operating system version of the device. | [optional] 
**PingStatus** | Pointer to **string** | The ping status of the device. | [optional] 
**ProductName** | Pointer to **string** | The product name of the device. | [optional] 
**SerialNumber** | Pointer to **string** | The serial number of the device. | [optional] 
**Status** | Pointer to **string** | The status of the device. | [optional] 
**Subnet** | Pointer to **string** | The subnet of the device. | [optional] 
**SysObjectId** | Pointer to **string** | The device &#x60;sys_object_id&#x60;. | [optional] 
**Tags** | Pointer to **[]string** | A list of tags associated with the device. | [optional] 
**Vendor** | Pointer to **string** | The vendor of the device. | [optional] 
**Version** | Pointer to **string** | The version of the device. | [optional] 

## Methods

### NewGetDeviceAttributes

`func NewGetDeviceAttributes() *GetDeviceAttributes`

NewGetDeviceAttributes instantiates a new GetDeviceAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetDeviceAttributesWithDefaults

`func NewGetDeviceAttributesWithDefaults() *GetDeviceAttributes`

NewGetDeviceAttributesWithDefaults instantiates a new GetDeviceAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *GetDeviceAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *GetDeviceAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *GetDeviceAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *GetDeviceAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDeviceType

`func (o *GetDeviceAttributes) GetDeviceType() string`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *GetDeviceAttributes) GetDeviceTypeOk() (*string, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *GetDeviceAttributes) SetDeviceType(v string)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *GetDeviceAttributes) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### GetIntegration

`func (o *GetDeviceAttributes) GetIntegration() string`

GetIntegration returns the Integration field if non-nil, zero value otherwise.

### GetIntegrationOk

`func (o *GetDeviceAttributes) GetIntegrationOk() (*string, bool)`

GetIntegrationOk returns a tuple with the Integration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegration

`func (o *GetDeviceAttributes) SetIntegration(v string)`

SetIntegration sets Integration field to given value.

### HasIntegration

`func (o *GetDeviceAttributes) HasIntegration() bool`

HasIntegration returns a boolean if a field has been set.

### GetIpAddress

`func (o *GetDeviceAttributes) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *GetDeviceAttributes) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *GetDeviceAttributes) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *GetDeviceAttributes) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.

### GetLocation

`func (o *GetDeviceAttributes) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *GetDeviceAttributes) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *GetDeviceAttributes) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *GetDeviceAttributes) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetModel

`func (o *GetDeviceAttributes) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *GetDeviceAttributes) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *GetDeviceAttributes) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *GetDeviceAttributes) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetName

`func (o *GetDeviceAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GetDeviceAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GetDeviceAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *GetDeviceAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOsHostname

`func (o *GetDeviceAttributes) GetOsHostname() string`

GetOsHostname returns the OsHostname field if non-nil, zero value otherwise.

### GetOsHostnameOk

`func (o *GetDeviceAttributes) GetOsHostnameOk() (*string, bool)`

GetOsHostnameOk returns a tuple with the OsHostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsHostname

`func (o *GetDeviceAttributes) SetOsHostname(v string)`

SetOsHostname sets OsHostname field to given value.

### HasOsHostname

`func (o *GetDeviceAttributes) HasOsHostname() bool`

HasOsHostname returns a boolean if a field has been set.

### GetOsName

`func (o *GetDeviceAttributes) GetOsName() string`

GetOsName returns the OsName field if non-nil, zero value otherwise.

### GetOsNameOk

`func (o *GetDeviceAttributes) GetOsNameOk() (*string, bool)`

GetOsNameOk returns a tuple with the OsName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsName

`func (o *GetDeviceAttributes) SetOsName(v string)`

SetOsName sets OsName field to given value.

### HasOsName

`func (o *GetDeviceAttributes) HasOsName() bool`

HasOsName returns a boolean if a field has been set.

### GetOsVersion

`func (o *GetDeviceAttributes) GetOsVersion() string`

GetOsVersion returns the OsVersion field if non-nil, zero value otherwise.

### GetOsVersionOk

`func (o *GetDeviceAttributes) GetOsVersionOk() (*string, bool)`

GetOsVersionOk returns a tuple with the OsVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsVersion

`func (o *GetDeviceAttributes) SetOsVersion(v string)`

SetOsVersion sets OsVersion field to given value.

### HasOsVersion

`func (o *GetDeviceAttributes) HasOsVersion() bool`

HasOsVersion returns a boolean if a field has been set.

### GetPingStatus

`func (o *GetDeviceAttributes) GetPingStatus() string`

GetPingStatus returns the PingStatus field if non-nil, zero value otherwise.

### GetPingStatusOk

`func (o *GetDeviceAttributes) GetPingStatusOk() (*string, bool)`

GetPingStatusOk returns a tuple with the PingStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPingStatus

`func (o *GetDeviceAttributes) SetPingStatus(v string)`

SetPingStatus sets PingStatus field to given value.

### HasPingStatus

`func (o *GetDeviceAttributes) HasPingStatus() bool`

HasPingStatus returns a boolean if a field has been set.

### GetProductName

`func (o *GetDeviceAttributes) GetProductName() string`

GetProductName returns the ProductName field if non-nil, zero value otherwise.

### GetProductNameOk

`func (o *GetDeviceAttributes) GetProductNameOk() (*string, bool)`

GetProductNameOk returns a tuple with the ProductName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductName

`func (o *GetDeviceAttributes) SetProductName(v string)`

SetProductName sets ProductName field to given value.

### HasProductName

`func (o *GetDeviceAttributes) HasProductName() bool`

HasProductName returns a boolean if a field has been set.

### GetSerialNumber

`func (o *GetDeviceAttributes) GetSerialNumber() string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *GetDeviceAttributes) GetSerialNumberOk() (*string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *GetDeviceAttributes) SetSerialNumber(v string)`

SetSerialNumber sets SerialNumber field to given value.

### HasSerialNumber

`func (o *GetDeviceAttributes) HasSerialNumber() bool`

HasSerialNumber returns a boolean if a field has been set.

### GetStatus

`func (o *GetDeviceAttributes) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetDeviceAttributes) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetDeviceAttributes) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *GetDeviceAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSubnet

`func (o *GetDeviceAttributes) GetSubnet() string`

GetSubnet returns the Subnet field if non-nil, zero value otherwise.

### GetSubnetOk

`func (o *GetDeviceAttributes) GetSubnetOk() (*string, bool)`

GetSubnetOk returns a tuple with the Subnet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubnet

`func (o *GetDeviceAttributes) SetSubnet(v string)`

SetSubnet sets Subnet field to given value.

### HasSubnet

`func (o *GetDeviceAttributes) HasSubnet() bool`

HasSubnet returns a boolean if a field has been set.

### GetSysObjectId

`func (o *GetDeviceAttributes) GetSysObjectId() string`

GetSysObjectId returns the SysObjectId field if non-nil, zero value otherwise.

### GetSysObjectIdOk

`func (o *GetDeviceAttributes) GetSysObjectIdOk() (*string, bool)`

GetSysObjectIdOk returns a tuple with the SysObjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSysObjectId

`func (o *GetDeviceAttributes) SetSysObjectId(v string)`

SetSysObjectId sets SysObjectId field to given value.

### HasSysObjectId

`func (o *GetDeviceAttributes) HasSysObjectId() bool`

HasSysObjectId returns a boolean if a field has been set.

### GetTags

`func (o *GetDeviceAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *GetDeviceAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *GetDeviceAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *GetDeviceAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetVendor

`func (o *GetDeviceAttributes) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *GetDeviceAttributes) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *GetDeviceAttributes) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *GetDeviceAttributes) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### GetVersion

`func (o *GetDeviceAttributes) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *GetDeviceAttributes) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *GetDeviceAttributes) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *GetDeviceAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


