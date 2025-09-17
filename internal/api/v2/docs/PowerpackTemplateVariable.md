# PowerpackTemplateVariable

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AvailableValues** | Pointer to **[]string** | The list of values that the template variable drop-down is limited to. | [optional] 
**Defaults** | Pointer to **[]string** | One or many template variable default values within the saved view, which are unioned together using &#x60;OR&#x60; if more than one is specified. | [optional] 
**Name** | **string** | The name of the variable. | 
**Prefix** | Pointer to **NullableString** | The tag prefix associated with the variable. Only tags with this prefix appear in the variable drop-down. | [optional] 

## Methods

### NewPowerpackTemplateVariable

`func NewPowerpackTemplateVariable(name string, ) *PowerpackTemplateVariable`

NewPowerpackTemplateVariable instantiates a new PowerpackTemplateVariable object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPowerpackTemplateVariableWithDefaults

`func NewPowerpackTemplateVariableWithDefaults() *PowerpackTemplateVariable`

NewPowerpackTemplateVariableWithDefaults instantiates a new PowerpackTemplateVariable object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvailableValues

`func (o *PowerpackTemplateVariable) GetAvailableValues() []string`

GetAvailableValues returns the AvailableValues field if non-nil, zero value otherwise.

### GetAvailableValuesOk

`func (o *PowerpackTemplateVariable) GetAvailableValuesOk() (*[]string, bool)`

GetAvailableValuesOk returns a tuple with the AvailableValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableValues

`func (o *PowerpackTemplateVariable) SetAvailableValues(v []string)`

SetAvailableValues sets AvailableValues field to given value.

### HasAvailableValues

`func (o *PowerpackTemplateVariable) HasAvailableValues() bool`

HasAvailableValues returns a boolean if a field has been set.

### SetAvailableValuesNil

`func (o *PowerpackTemplateVariable) SetAvailableValuesNil(b bool)`

 SetAvailableValuesNil sets the value for AvailableValues to be an explicit nil

### UnsetAvailableValues
`func (o *PowerpackTemplateVariable) UnsetAvailableValues()`

UnsetAvailableValues ensures that no value is present for AvailableValues, not even an explicit nil
### GetDefaults

`func (o *PowerpackTemplateVariable) GetDefaults() []string`

GetDefaults returns the Defaults field if non-nil, zero value otherwise.

### GetDefaultsOk

`func (o *PowerpackTemplateVariable) GetDefaultsOk() (*[]string, bool)`

GetDefaultsOk returns a tuple with the Defaults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaults

`func (o *PowerpackTemplateVariable) SetDefaults(v []string)`

SetDefaults sets Defaults field to given value.

### HasDefaults

`func (o *PowerpackTemplateVariable) HasDefaults() bool`

HasDefaults returns a boolean if a field has been set.

### GetName

`func (o *PowerpackTemplateVariable) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PowerpackTemplateVariable) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PowerpackTemplateVariable) SetName(v string)`

SetName sets Name field to given value.


### GetPrefix

`func (o *PowerpackTemplateVariable) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *PowerpackTemplateVariable) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *PowerpackTemplateVariable) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *PowerpackTemplateVariable) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.

### SetPrefixNil

`func (o *PowerpackTemplateVariable) SetPrefixNil(b bool)`

 SetPrefixNil sets the value for Prefix to be an explicit nil

### UnsetPrefix
`func (o *PowerpackTemplateVariable) UnsetPrefix()`

UnsetPrefix ensures that no value is present for Prefix, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


