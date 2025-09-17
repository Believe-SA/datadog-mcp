# AssetOperatingSystem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Operating system version. | [optional] 
**Name** | **string** | Operating system name. | 

## Methods

### NewAssetOperatingSystem

`func NewAssetOperatingSystem(name string, ) *AssetOperatingSystem`

NewAssetOperatingSystem instantiates a new AssetOperatingSystem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAssetOperatingSystemWithDefaults

`func NewAssetOperatingSystemWithDefaults() *AssetOperatingSystem`

NewAssetOperatingSystemWithDefaults instantiates a new AssetOperatingSystem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *AssetOperatingSystem) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AssetOperatingSystem) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AssetOperatingSystem) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AssetOperatingSystem) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetName

`func (o *AssetOperatingSystem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AssetOperatingSystem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AssetOperatingSystem) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


