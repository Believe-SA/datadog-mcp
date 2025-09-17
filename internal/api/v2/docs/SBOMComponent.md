# SBOMComponent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BomRef** | Pointer to **string** | An optional identifier that can be used to reference the component elsewhere in the BOM. | [optional] 
**Licenses** | Pointer to [**[]SBOMComponentLicense**](SBOMComponentLicense.md) | The software licenses of the SBOM component. | [optional] 
**Name** | **string** | The name of the component. This will often be a shortened, single name of the component. | 
**Properties** | Pointer to [**[]SBOMComponentProperty**](SBOMComponentProperty.md) | The custom properties of the component of the SBOM. | [optional] 
**Purl** | Pointer to **string** | Specifies the package-url (purl). The purl, if specified, MUST be valid and conform to the [specification](https://github.com/package-url/purl-spec). | [optional] 
**Supplier** | [**SBOMComponentSupplier**](SBOMComponentSupplier.md) |  | 
**Type** | [**SBOMComponentType**](SBOMComponentType.md) |  | 
**Version** | **string** | The component version. | 

## Methods

### NewSBOMComponent

`func NewSBOMComponent(name string, supplier SBOMComponentSupplier, type_ SBOMComponentType, version string, ) *SBOMComponent`

NewSBOMComponent instantiates a new SBOMComponent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSBOMComponentWithDefaults

`func NewSBOMComponentWithDefaults() *SBOMComponent`

NewSBOMComponentWithDefaults instantiates a new SBOMComponent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBomRef

`func (o *SBOMComponent) GetBomRef() string`

GetBomRef returns the BomRef field if non-nil, zero value otherwise.

### GetBomRefOk

`func (o *SBOMComponent) GetBomRefOk() (*string, bool)`

GetBomRefOk returns a tuple with the BomRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBomRef

`func (o *SBOMComponent) SetBomRef(v string)`

SetBomRef sets BomRef field to given value.

### HasBomRef

`func (o *SBOMComponent) HasBomRef() bool`

HasBomRef returns a boolean if a field has been set.

### GetLicenses

`func (o *SBOMComponent) GetLicenses() []SBOMComponentLicense`

GetLicenses returns the Licenses field if non-nil, zero value otherwise.

### GetLicensesOk

`func (o *SBOMComponent) GetLicensesOk() (*[]SBOMComponentLicense, bool)`

GetLicensesOk returns a tuple with the Licenses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenses

`func (o *SBOMComponent) SetLicenses(v []SBOMComponentLicense)`

SetLicenses sets Licenses field to given value.

### HasLicenses

`func (o *SBOMComponent) HasLicenses() bool`

HasLicenses returns a boolean if a field has been set.

### GetName

`func (o *SBOMComponent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SBOMComponent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SBOMComponent) SetName(v string)`

SetName sets Name field to given value.


### GetProperties

`func (o *SBOMComponent) GetProperties() []SBOMComponentProperty`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *SBOMComponent) GetPropertiesOk() (*[]SBOMComponentProperty, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *SBOMComponent) SetProperties(v []SBOMComponentProperty)`

SetProperties sets Properties field to given value.

### HasProperties

`func (o *SBOMComponent) HasProperties() bool`

HasProperties returns a boolean if a field has been set.

### GetPurl

`func (o *SBOMComponent) GetPurl() string`

GetPurl returns the Purl field if non-nil, zero value otherwise.

### GetPurlOk

`func (o *SBOMComponent) GetPurlOk() (*string, bool)`

GetPurlOk returns a tuple with the Purl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurl

`func (o *SBOMComponent) SetPurl(v string)`

SetPurl sets Purl field to given value.

### HasPurl

`func (o *SBOMComponent) HasPurl() bool`

HasPurl returns a boolean if a field has been set.

### GetSupplier

`func (o *SBOMComponent) GetSupplier() SBOMComponentSupplier`

GetSupplier returns the Supplier field if non-nil, zero value otherwise.

### GetSupplierOk

`func (o *SBOMComponent) GetSupplierOk() (*SBOMComponentSupplier, bool)`

GetSupplierOk returns a tuple with the Supplier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupplier

`func (o *SBOMComponent) SetSupplier(v SBOMComponentSupplier)`

SetSupplier sets Supplier field to given value.


### GetType

`func (o *SBOMComponent) GetType() SBOMComponentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SBOMComponent) GetTypeOk() (*SBOMComponentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SBOMComponent) SetType(v SBOMComponentType)`

SetType sets Type field to given value.


### GetVersion

`func (o *SBOMComponent) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SBOMComponent) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SBOMComponent) SetVersion(v string)`

SetVersion sets Version field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


