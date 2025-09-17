# WorkflowDataUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**WorkflowDataUpdateAttributes**](WorkflowDataUpdateAttributes.md) |  | 
**Id** | Pointer to **string** | The workflow identifier | [optional] 
**Relationships** | Pointer to [**WorkflowDataRelationships**](WorkflowDataRelationships.md) |  | [optional] 
**Type** | [**WorkflowDataType**](WorkflowDataType.md) |  | 

## Methods

### NewWorkflowDataUpdate

`func NewWorkflowDataUpdate(attributes WorkflowDataUpdateAttributes, type_ WorkflowDataType, ) *WorkflowDataUpdate`

NewWorkflowDataUpdate instantiates a new WorkflowDataUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkflowDataUpdateWithDefaults

`func NewWorkflowDataUpdateWithDefaults() *WorkflowDataUpdate`

NewWorkflowDataUpdateWithDefaults instantiates a new WorkflowDataUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *WorkflowDataUpdate) GetAttributes() WorkflowDataUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *WorkflowDataUpdate) GetAttributesOk() (*WorkflowDataUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *WorkflowDataUpdate) SetAttributes(v WorkflowDataUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *WorkflowDataUpdate) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WorkflowDataUpdate) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WorkflowDataUpdate) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *WorkflowDataUpdate) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *WorkflowDataUpdate) GetRelationships() WorkflowDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *WorkflowDataUpdate) GetRelationshipsOk() (*WorkflowDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *WorkflowDataUpdate) SetRelationships(v WorkflowDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *WorkflowDataUpdate) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *WorkflowDataUpdate) GetType() WorkflowDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *WorkflowDataUpdate) GetTypeOk() (*WorkflowDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *WorkflowDataUpdate) SetType(v WorkflowDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


