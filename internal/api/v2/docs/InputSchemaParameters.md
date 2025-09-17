# InputSchemaParameters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DefaultValue** | Pointer to **interface{}** | The &#x60;InputSchemaParameters&#x60; &#x60;defaultValue&#x60;. | [optional] 
**Description** | Pointer to **string** | The &#x60;InputSchemaParameters&#x60; &#x60;description&#x60;. | [optional] 
**Label** | Pointer to **string** | The &#x60;InputSchemaParameters&#x60; &#x60;label&#x60;. | [optional] 
**Name** | **string** | The &#x60;InputSchemaParameters&#x60; &#x60;name&#x60;. | 
**Type** | [**InputSchemaParametersType**](InputSchemaParametersType.md) |  | 

## Methods

### NewInputSchemaParameters

`func NewInputSchemaParameters(name string, type_ InputSchemaParametersType, ) *InputSchemaParameters`

NewInputSchemaParameters instantiates a new InputSchemaParameters object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInputSchemaParametersWithDefaults

`func NewInputSchemaParametersWithDefaults() *InputSchemaParameters`

NewInputSchemaParametersWithDefaults instantiates a new InputSchemaParameters object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDefaultValue

`func (o *InputSchemaParameters) GetDefaultValue() interface{}`

GetDefaultValue returns the DefaultValue field if non-nil, zero value otherwise.

### GetDefaultValueOk

`func (o *InputSchemaParameters) GetDefaultValueOk() (*interface{}, bool)`

GetDefaultValueOk returns a tuple with the DefaultValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultValue

`func (o *InputSchemaParameters) SetDefaultValue(v interface{})`

SetDefaultValue sets DefaultValue field to given value.

### HasDefaultValue

`func (o *InputSchemaParameters) HasDefaultValue() bool`

HasDefaultValue returns a boolean if a field has been set.

### SetDefaultValueNil

`func (o *InputSchemaParameters) SetDefaultValueNil(b bool)`

 SetDefaultValueNil sets the value for DefaultValue to be an explicit nil

### UnsetDefaultValue
`func (o *InputSchemaParameters) UnsetDefaultValue()`

UnsetDefaultValue ensures that no value is present for DefaultValue, not even an explicit nil
### GetDescription

`func (o *InputSchemaParameters) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *InputSchemaParameters) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *InputSchemaParameters) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *InputSchemaParameters) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetLabel

`func (o *InputSchemaParameters) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *InputSchemaParameters) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *InputSchemaParameters) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *InputSchemaParameters) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetName

`func (o *InputSchemaParameters) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *InputSchemaParameters) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *InputSchemaParameters) SetName(v string)`

SetName sets Name field to given value.


### GetType

`func (o *InputSchemaParameters) GetType() InputSchemaParametersType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *InputSchemaParameters) GetTypeOk() (*InputSchemaParametersType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *InputSchemaParameters) SetType(v InputSchemaParametersType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


