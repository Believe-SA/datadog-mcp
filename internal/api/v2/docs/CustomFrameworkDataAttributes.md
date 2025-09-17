# CustomFrameworkDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Framework Description | [optional] 
**Handle** | **string** | Framework Handle | 
**IconUrl** | Pointer to **string** | Framework Icon URL | [optional] 
**Name** | **string** | Framework Name | 
**Requirements** | [**[]CustomFrameworkRequirement**](CustomFrameworkRequirement.md) | Framework Requirements | 
**Version** | **string** | Framework Version | 

## Methods

### NewCustomFrameworkDataAttributes

`func NewCustomFrameworkDataAttributes(handle string, name string, requirements []CustomFrameworkRequirement, version string, ) *CustomFrameworkDataAttributes`

NewCustomFrameworkDataAttributes instantiates a new CustomFrameworkDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomFrameworkDataAttributesWithDefaults

`func NewCustomFrameworkDataAttributesWithDefaults() *CustomFrameworkDataAttributes`

NewCustomFrameworkDataAttributesWithDefaults instantiates a new CustomFrameworkDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *CustomFrameworkDataAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CustomFrameworkDataAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CustomFrameworkDataAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CustomFrameworkDataAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetHandle

`func (o *CustomFrameworkDataAttributes) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *CustomFrameworkDataAttributes) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *CustomFrameworkDataAttributes) SetHandle(v string)`

SetHandle sets Handle field to given value.


### GetIconUrl

`func (o *CustomFrameworkDataAttributes) GetIconUrl() string`

GetIconUrl returns the IconUrl field if non-nil, zero value otherwise.

### GetIconUrlOk

`func (o *CustomFrameworkDataAttributes) GetIconUrlOk() (*string, bool)`

GetIconUrlOk returns a tuple with the IconUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIconUrl

`func (o *CustomFrameworkDataAttributes) SetIconUrl(v string)`

SetIconUrl sets IconUrl field to given value.

### HasIconUrl

`func (o *CustomFrameworkDataAttributes) HasIconUrl() bool`

HasIconUrl returns a boolean if a field has been set.

### GetName

`func (o *CustomFrameworkDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CustomFrameworkDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CustomFrameworkDataAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetRequirements

`func (o *CustomFrameworkDataAttributes) GetRequirements() []CustomFrameworkRequirement`

GetRequirements returns the Requirements field if non-nil, zero value otherwise.

### GetRequirementsOk

`func (o *CustomFrameworkDataAttributes) GetRequirementsOk() (*[]CustomFrameworkRequirement, bool)`

GetRequirementsOk returns a tuple with the Requirements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequirements

`func (o *CustomFrameworkDataAttributes) SetRequirements(v []CustomFrameworkRequirement)`

SetRequirements sets Requirements field to given value.


### GetVersion

`func (o *CustomFrameworkDataAttributes) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *CustomFrameworkDataAttributes) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *CustomFrameworkDataAttributes) SetVersion(v string)`

SetVersion sets Version field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


