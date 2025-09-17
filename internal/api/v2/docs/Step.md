# Step

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ActionId** | **string** | The unique identifier of an action. | 
**CompletionGate** | Pointer to [**CompletionGate**](CompletionGate.md) |  | [optional] 
**ConnectionLabel** | Pointer to **string** | The unique identifier of a connection defined in the spec. | [optional] 
**Display** | Pointer to [**StepDisplay**](StepDisplay.md) |  | [optional] 
**ErrorHandlers** | Pointer to [**[]ErrorHandler**](ErrorHandler.md) | The &#x60;Step&#x60; &#x60;errorHandlers&#x60;. | [optional] 
**Name** | **string** | Name of the step. | 
**OutboundEdges** | Pointer to [**[]OutboundEdge**](OutboundEdge.md) | A list of subsequent actions to run. | [optional] 
**Parameters** | Pointer to [**[]Parameter**](Parameter.md) | A list of inputs for an action. | [optional] 
**ReadinessGate** | Pointer to [**ReadinessGate**](ReadinessGate.md) |  | [optional] 

## Methods

### NewStep

`func NewStep(actionId string, name string, ) *Step`

NewStep instantiates a new Step object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStepWithDefaults

`func NewStepWithDefaults() *Step`

NewStepWithDefaults instantiates a new Step object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActionId

`func (o *Step) GetActionId() string`

GetActionId returns the ActionId field if non-nil, zero value otherwise.

### GetActionIdOk

`func (o *Step) GetActionIdOk() (*string, bool)`

GetActionIdOk returns a tuple with the ActionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionId

`func (o *Step) SetActionId(v string)`

SetActionId sets ActionId field to given value.


### GetCompletionGate

`func (o *Step) GetCompletionGate() CompletionGate`

GetCompletionGate returns the CompletionGate field if non-nil, zero value otherwise.

### GetCompletionGateOk

`func (o *Step) GetCompletionGateOk() (*CompletionGate, bool)`

GetCompletionGateOk returns a tuple with the CompletionGate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletionGate

`func (o *Step) SetCompletionGate(v CompletionGate)`

SetCompletionGate sets CompletionGate field to given value.

### HasCompletionGate

`func (o *Step) HasCompletionGate() bool`

HasCompletionGate returns a boolean if a field has been set.

### GetConnectionLabel

`func (o *Step) GetConnectionLabel() string`

GetConnectionLabel returns the ConnectionLabel field if non-nil, zero value otherwise.

### GetConnectionLabelOk

`func (o *Step) GetConnectionLabelOk() (*string, bool)`

GetConnectionLabelOk returns a tuple with the ConnectionLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionLabel

`func (o *Step) SetConnectionLabel(v string)`

SetConnectionLabel sets ConnectionLabel field to given value.

### HasConnectionLabel

`func (o *Step) HasConnectionLabel() bool`

HasConnectionLabel returns a boolean if a field has been set.

### GetDisplay

`func (o *Step) GetDisplay() StepDisplay`

GetDisplay returns the Display field if non-nil, zero value otherwise.

### GetDisplayOk

`func (o *Step) GetDisplayOk() (*StepDisplay, bool)`

GetDisplayOk returns a tuple with the Display field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplay

`func (o *Step) SetDisplay(v StepDisplay)`

SetDisplay sets Display field to given value.

### HasDisplay

`func (o *Step) HasDisplay() bool`

HasDisplay returns a boolean if a field has been set.

### GetErrorHandlers

`func (o *Step) GetErrorHandlers() []ErrorHandler`

GetErrorHandlers returns the ErrorHandlers field if non-nil, zero value otherwise.

### GetErrorHandlersOk

`func (o *Step) GetErrorHandlersOk() (*[]ErrorHandler, bool)`

GetErrorHandlersOk returns a tuple with the ErrorHandlers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorHandlers

`func (o *Step) SetErrorHandlers(v []ErrorHandler)`

SetErrorHandlers sets ErrorHandlers field to given value.

### HasErrorHandlers

`func (o *Step) HasErrorHandlers() bool`

HasErrorHandlers returns a boolean if a field has been set.

### GetName

`func (o *Step) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Step) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Step) SetName(v string)`

SetName sets Name field to given value.


### GetOutboundEdges

`func (o *Step) GetOutboundEdges() []OutboundEdge`

GetOutboundEdges returns the OutboundEdges field if non-nil, zero value otherwise.

### GetOutboundEdgesOk

`func (o *Step) GetOutboundEdgesOk() (*[]OutboundEdge, bool)`

GetOutboundEdgesOk returns a tuple with the OutboundEdges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutboundEdges

`func (o *Step) SetOutboundEdges(v []OutboundEdge)`

SetOutboundEdges sets OutboundEdges field to given value.

### HasOutboundEdges

`func (o *Step) HasOutboundEdges() bool`

HasOutboundEdges returns a boolean if a field has been set.

### GetParameters

`func (o *Step) GetParameters() []Parameter`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *Step) GetParametersOk() (*[]Parameter, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *Step) SetParameters(v []Parameter)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *Step) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### GetReadinessGate

`func (o *Step) GetReadinessGate() ReadinessGate`

GetReadinessGate returns the ReadinessGate field if non-nil, zero value otherwise.

### GetReadinessGateOk

`func (o *Step) GetReadinessGateOk() (*ReadinessGate, bool)`

GetReadinessGateOk returns a tuple with the ReadinessGate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadinessGate

`func (o *Step) SetReadinessGate(v ReadinessGate)`

SetReadinessGate sets ReadinessGate field to given value.

### HasReadinessGate

`func (o *Step) HasReadinessGate() bool`

HasReadinessGate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


