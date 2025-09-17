# ActionQueryMockedOutputs

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | [**ActionQueryMockedOutputsEnabled**](ActionQueryMockedOutputsEnabled.md) |  | 
**Outputs** | Pointer to **string** | The mocked outputs of the action query, serialized as JSON. | [optional] 

## Methods

### NewActionQueryMockedOutputs

`func NewActionQueryMockedOutputs(enabled ActionQueryMockedOutputsEnabled, ) *ActionQueryMockedOutputs`

NewActionQueryMockedOutputs instantiates a new ActionQueryMockedOutputs object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionQueryMockedOutputsWithDefaults

`func NewActionQueryMockedOutputsWithDefaults() *ActionQueryMockedOutputs`

NewActionQueryMockedOutputsWithDefaults instantiates a new ActionQueryMockedOutputs object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *ActionQueryMockedOutputs) GetEnabled() ActionQueryMockedOutputsEnabled`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ActionQueryMockedOutputs) GetEnabledOk() (*ActionQueryMockedOutputsEnabled, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ActionQueryMockedOutputs) SetEnabled(v ActionQueryMockedOutputsEnabled)`

SetEnabled sets Enabled field to given value.


### GetOutputs

`func (o *ActionQueryMockedOutputs) GetOutputs() string`

GetOutputs returns the Outputs field if non-nil, zero value otherwise.

### GetOutputsOk

`func (o *ActionQueryMockedOutputs) GetOutputsOk() (*string, bool)`

GetOutputsOk returns a tuple with the Outputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputs

`func (o *ActionQueryMockedOutputs) SetOutputs(v string)`

SetOutputs sets Outputs field to given value.

### HasOutputs

`func (o *ActionQueryMockedOutputs) HasOutputs() bool`

HasOutputs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


