# ActionQueryMockedOutputsObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | [**ActionQueryMockedOutputsEnabled**](ActionQueryMockedOutputsEnabled.md) |  | 
**Outputs** | Pointer to **string** | The mocked outputs of the action query, serialized as JSON. | [optional] 

## Methods

### NewActionQueryMockedOutputsObject

`func NewActionQueryMockedOutputsObject(enabled ActionQueryMockedOutputsEnabled, ) *ActionQueryMockedOutputsObject`

NewActionQueryMockedOutputsObject instantiates a new ActionQueryMockedOutputsObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionQueryMockedOutputsObjectWithDefaults

`func NewActionQueryMockedOutputsObjectWithDefaults() *ActionQueryMockedOutputsObject`

NewActionQueryMockedOutputsObjectWithDefaults instantiates a new ActionQueryMockedOutputsObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *ActionQueryMockedOutputsObject) GetEnabled() ActionQueryMockedOutputsEnabled`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ActionQueryMockedOutputsObject) GetEnabledOk() (*ActionQueryMockedOutputsEnabled, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ActionQueryMockedOutputsObject) SetEnabled(v ActionQueryMockedOutputsEnabled)`

SetEnabled sets Enabled field to given value.


### GetOutputs

`func (o *ActionQueryMockedOutputsObject) GetOutputs() string`

GetOutputs returns the Outputs field if non-nil, zero value otherwise.

### GetOutputsOk

`func (o *ActionQueryMockedOutputsObject) GetOutputsOk() (*string, bool)`

GetOutputsOk returns a tuple with the Outputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputs

`func (o *ActionQueryMockedOutputsObject) SetOutputs(v string)`

SetOutputs sets Outputs field to given value.

### HasOutputs

`func (o *ActionQueryMockedOutputsObject) HasOutputs() bool`

HasOutputs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


