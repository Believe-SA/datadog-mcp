# Project

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ProjectAttributes**](ProjectAttributes.md) |  | 
**Id** | **string** | The Project&#39;s identifier | 
**Relationships** | Pointer to [**ProjectRelationships**](ProjectRelationships.md) |  | [optional] 
**Type** | [**ProjectResourceType**](ProjectResourceType.md) |  | [default to PROJECT]

## Methods

### NewProject

`func NewProject(attributes ProjectAttributes, id string, type_ ProjectResourceType, ) *Project`

NewProject instantiates a new Project object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProjectWithDefaults

`func NewProjectWithDefaults() *Project`

NewProjectWithDefaults instantiates a new Project object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Project) GetAttributes() ProjectAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Project) GetAttributesOk() (*ProjectAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Project) SetAttributes(v ProjectAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *Project) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Project) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Project) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *Project) GetRelationships() ProjectRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *Project) GetRelationshipsOk() (*ProjectRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *Project) SetRelationships(v ProjectRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *Project) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *Project) GetType() ProjectResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Project) GetTypeOk() (*ProjectResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Project) SetType(v ProjectResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


