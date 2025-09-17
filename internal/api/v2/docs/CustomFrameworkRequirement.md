# CustomFrameworkRequirement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Controls** | [**[]CustomFrameworkControl**](CustomFrameworkControl.md) | Requirement Controls. | 
**Name** | **string** | Requirement Name. | 

## Methods

### NewCustomFrameworkRequirement

`func NewCustomFrameworkRequirement(controls []CustomFrameworkControl, name string, ) *CustomFrameworkRequirement`

NewCustomFrameworkRequirement instantiates a new CustomFrameworkRequirement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomFrameworkRequirementWithDefaults

`func NewCustomFrameworkRequirementWithDefaults() *CustomFrameworkRequirement`

NewCustomFrameworkRequirementWithDefaults instantiates a new CustomFrameworkRequirement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetControls

`func (o *CustomFrameworkRequirement) GetControls() []CustomFrameworkControl`

GetControls returns the Controls field if non-nil, zero value otherwise.

### GetControlsOk

`func (o *CustomFrameworkRequirement) GetControlsOk() (*[]CustomFrameworkControl, bool)`

GetControlsOk returns a tuple with the Controls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControls

`func (o *CustomFrameworkRequirement) SetControls(v []CustomFrameworkControl)`

SetControls sets Controls field to given value.


### GetName

`func (o *CustomFrameworkRequirement) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CustomFrameworkRequirement) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CustomFrameworkRequirement) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


