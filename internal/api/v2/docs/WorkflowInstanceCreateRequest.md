# WorkflowInstanceCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Meta** | Pointer to [**WorkflowInstanceCreateMeta**](WorkflowInstanceCreateMeta.md) |  | [optional] 

## Methods

### NewWorkflowInstanceCreateRequest

`func NewWorkflowInstanceCreateRequest() *WorkflowInstanceCreateRequest`

NewWorkflowInstanceCreateRequest instantiates a new WorkflowInstanceCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkflowInstanceCreateRequestWithDefaults

`func NewWorkflowInstanceCreateRequestWithDefaults() *WorkflowInstanceCreateRequest`

NewWorkflowInstanceCreateRequestWithDefaults instantiates a new WorkflowInstanceCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMeta

`func (o *WorkflowInstanceCreateRequest) GetMeta() WorkflowInstanceCreateMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *WorkflowInstanceCreateRequest) GetMetaOk() (*WorkflowInstanceCreateMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *WorkflowInstanceCreateRequest) SetMeta(v WorkflowInstanceCreateMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *WorkflowInstanceCreateRequest) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


