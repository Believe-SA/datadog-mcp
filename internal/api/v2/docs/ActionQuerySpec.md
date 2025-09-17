# ActionQuerySpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConnectionGroup** | Pointer to [**ActionQuerySpecConnectionGroup**](ActionQuerySpecConnectionGroup.md) |  | [optional] 
**ConnectionId** | Pointer to **string** | The ID of the custom connection to use for this action query. | [optional] 
**Fqn** | **string** | The fully qualified name of the action type. | 
**Inputs** | Pointer to [**ActionQuerySpecInputs**](ActionQuerySpecInputs.md) |  | [optional] 

## Methods

### NewActionQuerySpec

`func NewActionQuerySpec(fqn string, ) *ActionQuerySpec`

NewActionQuerySpec instantiates a new ActionQuerySpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionQuerySpecWithDefaults

`func NewActionQuerySpecWithDefaults() *ActionQuerySpec`

NewActionQuerySpecWithDefaults instantiates a new ActionQuerySpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConnectionGroup

`func (o *ActionQuerySpec) GetConnectionGroup() ActionQuerySpecConnectionGroup`

GetConnectionGroup returns the ConnectionGroup field if non-nil, zero value otherwise.

### GetConnectionGroupOk

`func (o *ActionQuerySpec) GetConnectionGroupOk() (*ActionQuerySpecConnectionGroup, bool)`

GetConnectionGroupOk returns a tuple with the ConnectionGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionGroup

`func (o *ActionQuerySpec) SetConnectionGroup(v ActionQuerySpecConnectionGroup)`

SetConnectionGroup sets ConnectionGroup field to given value.

### HasConnectionGroup

`func (o *ActionQuerySpec) HasConnectionGroup() bool`

HasConnectionGroup returns a boolean if a field has been set.

### GetConnectionId

`func (o *ActionQuerySpec) GetConnectionId() string`

GetConnectionId returns the ConnectionId field if non-nil, zero value otherwise.

### GetConnectionIdOk

`func (o *ActionQuerySpec) GetConnectionIdOk() (*string, bool)`

GetConnectionIdOk returns a tuple with the ConnectionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionId

`func (o *ActionQuerySpec) SetConnectionId(v string)`

SetConnectionId sets ConnectionId field to given value.

### HasConnectionId

`func (o *ActionQuerySpec) HasConnectionId() bool`

HasConnectionId returns a boolean if a field has been set.

### GetFqn

`func (o *ActionQuerySpec) GetFqn() string`

GetFqn returns the Fqn field if non-nil, zero value otherwise.

### GetFqnOk

`func (o *ActionQuerySpec) GetFqnOk() (*string, bool)`

GetFqnOk returns a tuple with the Fqn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFqn

`func (o *ActionQuerySpec) SetFqn(v string)`

SetFqn sets Fqn field to given value.


### GetInputs

`func (o *ActionQuerySpec) GetInputs() ActionQuerySpecInputs`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ActionQuerySpec) GetInputsOk() (*ActionQuerySpecInputs, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ActionQuerySpec) SetInputs(v ActionQuerySpecInputs)`

SetInputs sets Inputs field to given value.

### HasInputs

`func (o *ActionQuerySpec) HasInputs() bool`

HasInputs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


