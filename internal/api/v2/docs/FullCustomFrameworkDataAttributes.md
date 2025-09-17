# FullCustomFrameworkDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Handle** | **string** | Framework Handle | 
**IconUrl** | Pointer to **string** | Framework Icon URL | [optional] 
**Name** | **string** | Framework Name | 
**Requirements** | [**[]CustomFrameworkRequirement**](CustomFrameworkRequirement.md) | Framework Requirements | 
**Version** | **string** | Framework Version | 

## Methods

### NewFullCustomFrameworkDataAttributes

`func NewFullCustomFrameworkDataAttributes(handle string, name string, requirements []CustomFrameworkRequirement, version string, ) *FullCustomFrameworkDataAttributes`

NewFullCustomFrameworkDataAttributes instantiates a new FullCustomFrameworkDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFullCustomFrameworkDataAttributesWithDefaults

`func NewFullCustomFrameworkDataAttributesWithDefaults() *FullCustomFrameworkDataAttributes`

NewFullCustomFrameworkDataAttributesWithDefaults instantiates a new FullCustomFrameworkDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHandle

`func (o *FullCustomFrameworkDataAttributes) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *FullCustomFrameworkDataAttributes) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *FullCustomFrameworkDataAttributes) SetHandle(v string)`

SetHandle sets Handle field to given value.


### GetIconUrl

`func (o *FullCustomFrameworkDataAttributes) GetIconUrl() string`

GetIconUrl returns the IconUrl field if non-nil, zero value otherwise.

### GetIconUrlOk

`func (o *FullCustomFrameworkDataAttributes) GetIconUrlOk() (*string, bool)`

GetIconUrlOk returns a tuple with the IconUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIconUrl

`func (o *FullCustomFrameworkDataAttributes) SetIconUrl(v string)`

SetIconUrl sets IconUrl field to given value.

### HasIconUrl

`func (o *FullCustomFrameworkDataAttributes) HasIconUrl() bool`

HasIconUrl returns a boolean if a field has been set.

### GetName

`func (o *FullCustomFrameworkDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *FullCustomFrameworkDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *FullCustomFrameworkDataAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetRequirements

`func (o *FullCustomFrameworkDataAttributes) GetRequirements() []CustomFrameworkRequirement`

GetRequirements returns the Requirements field if non-nil, zero value otherwise.

### GetRequirementsOk

`func (o *FullCustomFrameworkDataAttributes) GetRequirementsOk() (*[]CustomFrameworkRequirement, bool)`

GetRequirementsOk returns a tuple with the Requirements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequirements

`func (o *FullCustomFrameworkDataAttributes) SetRequirements(v []CustomFrameworkRequirement)`

SetRequirements sets Requirements field to given value.


### GetVersion

`func (o *FullCustomFrameworkDataAttributes) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *FullCustomFrameworkDataAttributes) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *FullCustomFrameworkDataAttributes) SetVersion(v string)`

SetVersion sets Version field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


