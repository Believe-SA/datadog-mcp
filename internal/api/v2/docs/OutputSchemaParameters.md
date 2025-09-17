# OutputSchemaParameters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DefaultValue** | Pointer to **interface{}** | The &#x60;OutputSchemaParameters&#x60; &#x60;defaultValue&#x60;. | [optional] 
**Description** | Pointer to **string** | The &#x60;OutputSchemaParameters&#x60; &#x60;description&#x60;. | [optional] 
**Label** | Pointer to **string** | The &#x60;OutputSchemaParameters&#x60; &#x60;label&#x60;. | [optional] 
**Name** | **string** | The &#x60;OutputSchemaParameters&#x60; &#x60;name&#x60;. | 
**Type** | [**OutputSchemaParametersType**](OutputSchemaParametersType.md) |  | 
**Value** | Pointer to **interface{}** | The &#x60;OutputSchemaParameters&#x60; &#x60;value&#x60;. | [optional] 

## Methods

### NewOutputSchemaParameters

`func NewOutputSchemaParameters(name string, type_ OutputSchemaParametersType, ) *OutputSchemaParameters`

NewOutputSchemaParameters instantiates a new OutputSchemaParameters object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOutputSchemaParametersWithDefaults

`func NewOutputSchemaParametersWithDefaults() *OutputSchemaParameters`

NewOutputSchemaParametersWithDefaults instantiates a new OutputSchemaParameters object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDefaultValue

`func (o *OutputSchemaParameters) GetDefaultValue() interface{}`

GetDefaultValue returns the DefaultValue field if non-nil, zero value otherwise.

### GetDefaultValueOk

`func (o *OutputSchemaParameters) GetDefaultValueOk() (*interface{}, bool)`

GetDefaultValueOk returns a tuple with the DefaultValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultValue

`func (o *OutputSchemaParameters) SetDefaultValue(v interface{})`

SetDefaultValue sets DefaultValue field to given value.

### HasDefaultValue

`func (o *OutputSchemaParameters) HasDefaultValue() bool`

HasDefaultValue returns a boolean if a field has been set.

### SetDefaultValueNil

`func (o *OutputSchemaParameters) SetDefaultValueNil(b bool)`

 SetDefaultValueNil sets the value for DefaultValue to be an explicit nil

### UnsetDefaultValue
`func (o *OutputSchemaParameters) UnsetDefaultValue()`

UnsetDefaultValue ensures that no value is present for DefaultValue, not even an explicit nil
### GetDescription

`func (o *OutputSchemaParameters) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OutputSchemaParameters) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OutputSchemaParameters) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OutputSchemaParameters) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetLabel

`func (o *OutputSchemaParameters) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *OutputSchemaParameters) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *OutputSchemaParameters) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *OutputSchemaParameters) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetName

`func (o *OutputSchemaParameters) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OutputSchemaParameters) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OutputSchemaParameters) SetName(v string)`

SetName sets Name field to given value.


### GetType

`func (o *OutputSchemaParameters) GetType() OutputSchemaParametersType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OutputSchemaParameters) GetTypeOk() (*OutputSchemaParametersType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OutputSchemaParameters) SetType(v OutputSchemaParametersType)`

SetType sets Type field to given value.


### GetValue

`func (o *OutputSchemaParameters) GetValue() interface{}`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *OutputSchemaParameters) GetValueOk() (*interface{}, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *OutputSchemaParameters) SetValue(v interface{})`

SetValue sets Value field to given value.

### HasValue

`func (o *OutputSchemaParameters) HasValue() bool`

HasValue returns a boolean if a field has been set.

### SetValueNil

`func (o *OutputSchemaParameters) SetValueNil(b bool)`

 SetValueNil sets the value for Value to be an explicit nil

### UnsetValue
`func (o *OutputSchemaParameters) UnsetValue()`

UnsetValue ensures that no value is present for Value, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


