# ContainerImageFlavor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuiltAt** | Pointer to **string** | Time the platform-specific Container Image was built. | [optional] 
**OsArchitecture** | Pointer to **string** | Operating System architecture supported by the Container Image. | [optional] 
**OsName** | Pointer to **string** | Operating System name supported by the Container Image. | [optional] 
**OsVersion** | Pointer to **string** | Operating System version supported by the Container Image. | [optional] 
**Size** | Pointer to **int64** | Size of the platform-specific Container Image. | [optional] 

## Methods

### NewContainerImageFlavor

`func NewContainerImageFlavor() *ContainerImageFlavor`

NewContainerImageFlavor instantiates a new ContainerImageFlavor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerImageFlavorWithDefaults

`func NewContainerImageFlavorWithDefaults() *ContainerImageFlavor`

NewContainerImageFlavorWithDefaults instantiates a new ContainerImageFlavor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuiltAt

`func (o *ContainerImageFlavor) GetBuiltAt() string`

GetBuiltAt returns the BuiltAt field if non-nil, zero value otherwise.

### GetBuiltAtOk

`func (o *ContainerImageFlavor) GetBuiltAtOk() (*string, bool)`

GetBuiltAtOk returns a tuple with the BuiltAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuiltAt

`func (o *ContainerImageFlavor) SetBuiltAt(v string)`

SetBuiltAt sets BuiltAt field to given value.

### HasBuiltAt

`func (o *ContainerImageFlavor) HasBuiltAt() bool`

HasBuiltAt returns a boolean if a field has been set.

### GetOsArchitecture

`func (o *ContainerImageFlavor) GetOsArchitecture() string`

GetOsArchitecture returns the OsArchitecture field if non-nil, zero value otherwise.

### GetOsArchitectureOk

`func (o *ContainerImageFlavor) GetOsArchitectureOk() (*string, bool)`

GetOsArchitectureOk returns a tuple with the OsArchitecture field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsArchitecture

`func (o *ContainerImageFlavor) SetOsArchitecture(v string)`

SetOsArchitecture sets OsArchitecture field to given value.

### HasOsArchitecture

`func (o *ContainerImageFlavor) HasOsArchitecture() bool`

HasOsArchitecture returns a boolean if a field has been set.

### GetOsName

`func (o *ContainerImageFlavor) GetOsName() string`

GetOsName returns the OsName field if non-nil, zero value otherwise.

### GetOsNameOk

`func (o *ContainerImageFlavor) GetOsNameOk() (*string, bool)`

GetOsNameOk returns a tuple with the OsName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsName

`func (o *ContainerImageFlavor) SetOsName(v string)`

SetOsName sets OsName field to given value.

### HasOsName

`func (o *ContainerImageFlavor) HasOsName() bool`

HasOsName returns a boolean if a field has been set.

### GetOsVersion

`func (o *ContainerImageFlavor) GetOsVersion() string`

GetOsVersion returns the OsVersion field if non-nil, zero value otherwise.

### GetOsVersionOk

`func (o *ContainerImageFlavor) GetOsVersionOk() (*string, bool)`

GetOsVersionOk returns a tuple with the OsVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsVersion

`func (o *ContainerImageFlavor) SetOsVersion(v string)`

SetOsVersion sets OsVersion field to given value.

### HasOsVersion

`func (o *ContainerImageFlavor) HasOsVersion() bool`

HasOsVersion returns a boolean if a field has been set.

### GetSize

`func (o *ContainerImageFlavor) GetSize() int64`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *ContainerImageFlavor) GetSizeOk() (*int64, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *ContainerImageFlavor) SetSize(v int64)`

SetSize sets Size field to given value.

### HasSize

`func (o *ContainerImageFlavor) HasSize() bool`

HasSize returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


