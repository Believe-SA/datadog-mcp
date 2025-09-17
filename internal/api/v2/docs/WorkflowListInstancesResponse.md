# WorkflowListInstancesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]WorkflowInstanceListItem**](WorkflowInstanceListItem.md) | A list of workflow instances. | [optional] 
**Meta** | Pointer to [**WorkflowListInstancesResponseMeta**](WorkflowListInstancesResponseMeta.md) |  | [optional] 

## Methods

### NewWorkflowListInstancesResponse

`func NewWorkflowListInstancesResponse() *WorkflowListInstancesResponse`

NewWorkflowListInstancesResponse instantiates a new WorkflowListInstancesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkflowListInstancesResponseWithDefaults

`func NewWorkflowListInstancesResponseWithDefaults() *WorkflowListInstancesResponse`

NewWorkflowListInstancesResponseWithDefaults instantiates a new WorkflowListInstancesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *WorkflowListInstancesResponse) GetData() []WorkflowInstanceListItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *WorkflowListInstancesResponse) GetDataOk() (*[]WorkflowInstanceListItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *WorkflowListInstancesResponse) SetData(v []WorkflowInstanceListItem)`

SetData sets Data field to given value.

### HasData

`func (o *WorkflowListInstancesResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *WorkflowListInstancesResponse) GetMeta() WorkflowListInstancesResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *WorkflowListInstancesResponse) GetMetaOk() (*WorkflowListInstancesResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *WorkflowListInstancesResponse) SetMeta(v WorkflowListInstancesResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *WorkflowListInstancesResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


