# CaseCreateRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assignee** | Pointer to [**NullableNullableUserRelationship**](NullableUserRelationship.md) |  | [optional] 
**Project** | [**ProjectRelationship**](ProjectRelationship.md) |  | 

## Methods

### NewCaseCreateRelationships

`func NewCaseCreateRelationships(project ProjectRelationship, ) *CaseCreateRelationships`

NewCaseCreateRelationships instantiates a new CaseCreateRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCaseCreateRelationshipsWithDefaults

`func NewCaseCreateRelationshipsWithDefaults() *CaseCreateRelationships`

NewCaseCreateRelationshipsWithDefaults instantiates a new CaseCreateRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignee

`func (o *CaseCreateRelationships) GetAssignee() NullableUserRelationship`

GetAssignee returns the Assignee field if non-nil, zero value otherwise.

### GetAssigneeOk

`func (o *CaseCreateRelationships) GetAssigneeOk() (*NullableUserRelationship, bool)`

GetAssigneeOk returns a tuple with the Assignee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignee

`func (o *CaseCreateRelationships) SetAssignee(v NullableUserRelationship)`

SetAssignee sets Assignee field to given value.

### HasAssignee

`func (o *CaseCreateRelationships) HasAssignee() bool`

HasAssignee returns a boolean if a field has been set.

### SetAssigneeNil

`func (o *CaseCreateRelationships) SetAssigneeNil(b bool)`

 SetAssigneeNil sets the value for Assignee to be an explicit nil

### UnsetAssignee
`func (o *CaseCreateRelationships) UnsetAssignee()`

UnsetAssignee ensures that no value is present for Assignee, not even an explicit nil
### GetProject

`func (o *CaseCreateRelationships) GetProject() ProjectRelationship`

GetProject returns the Project field if non-nil, zero value otherwise.

### GetProjectOk

`func (o *CaseCreateRelationships) GetProjectOk() (*ProjectRelationship, bool)`

GetProjectOk returns a tuple with the Project field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProject

`func (o *CaseCreateRelationships) SetProject(v ProjectRelationship)`

SetProject sets Project field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


