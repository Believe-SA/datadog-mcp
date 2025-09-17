# WorkflowData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**WorkflowDataAttributes**](WorkflowDataAttributes.md) |  | 
**Id** | Pointer to **string** | The workflow identifier | [optional] [readonly] 
**Relationships** | Pointer to [**WorkflowDataRelationships**](WorkflowDataRelationships.md) |  | [optional] 
**Type** | [**WorkflowDataType**](WorkflowDataType.md) |  | 

## Methods

### NewWorkflowData

`func NewWorkflowData(attributes WorkflowDataAttributes, type_ WorkflowDataType, ) *WorkflowData`

NewWorkflowData instantiates a new WorkflowData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkflowDataWithDefaults

`func NewWorkflowDataWithDefaults() *WorkflowData`

NewWorkflowDataWithDefaults instantiates a new WorkflowData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *WorkflowData) GetAttributes() WorkflowDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *WorkflowData) GetAttributesOk() (*WorkflowDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *WorkflowData) SetAttributes(v WorkflowDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *WorkflowData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WorkflowData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WorkflowData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *WorkflowData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *WorkflowData) GetRelationships() WorkflowDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *WorkflowData) GetRelationshipsOk() (*WorkflowDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *WorkflowData) SetRelationships(v WorkflowDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *WorkflowData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *WorkflowData) GetType() WorkflowDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *WorkflowData) GetTypeOk() (*WorkflowDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *WorkflowData) SetType(v WorkflowDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


