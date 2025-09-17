# SBOMAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BomFormat** | **string** | Specifies the format of the BOM. This helps to identify the file as CycloneDX since BOM do not have a filename convention nor does JSON schema support namespaces. This value MUST be &#x60;CycloneDX&#x60;. | 
**Components** | [**[]SBOMComponent**](SBOMComponent.md) | A list of software and hardware components. | 
**Dependencies** | [**[]SBOMComponentDependency**](SBOMComponentDependency.md) | List of dependencies between components of the SBOM. | 
**Metadata** | [**SBOMMetadata**](SBOMMetadata.md) |  | 
**SerialNumber** | **string** | Every BOM generated has a unique serial number, even if the contents of the BOM have not changed overt time. The serial number follows [RFC-4122](https://datatracker.ietf.org/doc/html/rfc4122) | 
**SpecVersion** | [**SpecVersion**](SpecVersion.md) |  | 
**Version** | **int64** | It increments when a BOM is modified. The default value is 1. | 

## Methods

### NewSBOMAttributes

`func NewSBOMAttributes(bomFormat string, components []SBOMComponent, dependencies []SBOMComponentDependency, metadata SBOMMetadata, serialNumber string, specVersion SpecVersion, version int64, ) *SBOMAttributes`

NewSBOMAttributes instantiates a new SBOMAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSBOMAttributesWithDefaults

`func NewSBOMAttributesWithDefaults() *SBOMAttributes`

NewSBOMAttributesWithDefaults instantiates a new SBOMAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBomFormat

`func (o *SBOMAttributes) GetBomFormat() string`

GetBomFormat returns the BomFormat field if non-nil, zero value otherwise.

### GetBomFormatOk

`func (o *SBOMAttributes) GetBomFormatOk() (*string, bool)`

GetBomFormatOk returns a tuple with the BomFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBomFormat

`func (o *SBOMAttributes) SetBomFormat(v string)`

SetBomFormat sets BomFormat field to given value.


### GetComponents

`func (o *SBOMAttributes) GetComponents() []SBOMComponent`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *SBOMAttributes) GetComponentsOk() (*[]SBOMComponent, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *SBOMAttributes) SetComponents(v []SBOMComponent)`

SetComponents sets Components field to given value.


### GetDependencies

`func (o *SBOMAttributes) GetDependencies() []SBOMComponentDependency`

GetDependencies returns the Dependencies field if non-nil, zero value otherwise.

### GetDependenciesOk

`func (o *SBOMAttributes) GetDependenciesOk() (*[]SBOMComponentDependency, bool)`

GetDependenciesOk returns a tuple with the Dependencies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDependencies

`func (o *SBOMAttributes) SetDependencies(v []SBOMComponentDependency)`

SetDependencies sets Dependencies field to given value.


### GetMetadata

`func (o *SBOMAttributes) GetMetadata() SBOMMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *SBOMAttributes) GetMetadataOk() (*SBOMMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *SBOMAttributes) SetMetadata(v SBOMMetadata)`

SetMetadata sets Metadata field to given value.


### GetSerialNumber

`func (o *SBOMAttributes) GetSerialNumber() string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *SBOMAttributes) GetSerialNumberOk() (*string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *SBOMAttributes) SetSerialNumber(v string)`

SetSerialNumber sets SerialNumber field to given value.


### GetSpecVersion

`func (o *SBOMAttributes) GetSpecVersion() SpecVersion`

GetSpecVersion returns the SpecVersion field if non-nil, zero value otherwise.

### GetSpecVersionOk

`func (o *SBOMAttributes) GetSpecVersionOk() (*SpecVersion, bool)`

GetSpecVersionOk returns a tuple with the SpecVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpecVersion

`func (o *SBOMAttributes) SetSpecVersion(v SpecVersion)`

SetSpecVersion sets SpecVersion field to given value.


### GetVersion

`func (o *SBOMAttributes) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SBOMAttributes) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SBOMAttributes) SetVersion(v int64)`

SetVersion sets Version field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


