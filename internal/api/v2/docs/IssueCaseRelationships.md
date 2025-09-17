# IssueCaseRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assignee** | Pointer to [**NullableNullableUserRelationship**](NullableUserRelationship.md) |  | [optional] 
**CreatedBy** | Pointer to [**NullableNullableUserRelationship**](NullableUserRelationship.md) |  | [optional] 
**ModifiedBy** | Pointer to [**NullableNullableUserRelationship**](NullableUserRelationship.md) |  | [optional] 
**Project** | Pointer to [**ProjectRelationship**](ProjectRelationship.md) |  | [optional] 

## Methods

### NewIssueCaseRelationships

`func NewIssueCaseRelationships() *IssueCaseRelationships`

NewIssueCaseRelationships instantiates a new IssueCaseRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueCaseRelationshipsWithDefaults

`func NewIssueCaseRelationshipsWithDefaults() *IssueCaseRelationships`

NewIssueCaseRelationshipsWithDefaults instantiates a new IssueCaseRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignee

`func (o *IssueCaseRelationships) GetAssignee() NullableUserRelationship`

GetAssignee returns the Assignee field if non-nil, zero value otherwise.

### GetAssigneeOk

`func (o *IssueCaseRelationships) GetAssigneeOk() (*NullableUserRelationship, bool)`

GetAssigneeOk returns a tuple with the Assignee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignee

`func (o *IssueCaseRelationships) SetAssignee(v NullableUserRelationship)`

SetAssignee sets Assignee field to given value.

### HasAssignee

`func (o *IssueCaseRelationships) HasAssignee() bool`

HasAssignee returns a boolean if a field has been set.

### SetAssigneeNil

`func (o *IssueCaseRelationships) SetAssigneeNil(b bool)`

 SetAssigneeNil sets the value for Assignee to be an explicit nil

### UnsetAssignee
`func (o *IssueCaseRelationships) UnsetAssignee()`

UnsetAssignee ensures that no value is present for Assignee, not even an explicit nil
### GetCreatedBy

`func (o *IssueCaseRelationships) GetCreatedBy() NullableUserRelationship`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *IssueCaseRelationships) GetCreatedByOk() (*NullableUserRelationship, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *IssueCaseRelationships) SetCreatedBy(v NullableUserRelationship)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *IssueCaseRelationships) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### SetCreatedByNil

`func (o *IssueCaseRelationships) SetCreatedByNil(b bool)`

 SetCreatedByNil sets the value for CreatedBy to be an explicit nil

### UnsetCreatedBy
`func (o *IssueCaseRelationships) UnsetCreatedBy()`

UnsetCreatedBy ensures that no value is present for CreatedBy, not even an explicit nil
### GetModifiedBy

`func (o *IssueCaseRelationships) GetModifiedBy() NullableUserRelationship`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *IssueCaseRelationships) GetModifiedByOk() (*NullableUserRelationship, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *IssueCaseRelationships) SetModifiedBy(v NullableUserRelationship)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *IssueCaseRelationships) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### SetModifiedByNil

`func (o *IssueCaseRelationships) SetModifiedByNil(b bool)`

 SetModifiedByNil sets the value for ModifiedBy to be an explicit nil

### UnsetModifiedBy
`func (o *IssueCaseRelationships) UnsetModifiedBy()`

UnsetModifiedBy ensures that no value is present for ModifiedBy, not even an explicit nil
### GetProject

`func (o *IssueCaseRelationships) GetProject() ProjectRelationship`

GetProject returns the Project field if non-nil, zero value otherwise.

### GetProjectOk

`func (o *IssueCaseRelationships) GetProjectOk() (*ProjectRelationship, bool)`

GetProjectOk returns a tuple with the Project field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProject

`func (o *IssueCaseRelationships) SetProject(v ProjectRelationship)`

SetProject sets Project field to given value.

### HasProject

`func (o *IssueCaseRelationships) HasProject() bool`

HasProject returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


