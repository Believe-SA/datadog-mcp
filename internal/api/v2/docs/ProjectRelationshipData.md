# ProjectRelationshipData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | A unique identifier that represents the project | 
**Type** | [**ProjectResourceType**](ProjectResourceType.md) |  | [default to PROJECT]

## Methods

### NewProjectRelationshipData

`func NewProjectRelationshipData(id string, type_ ProjectResourceType, ) *ProjectRelationshipData`

NewProjectRelationshipData instantiates a new ProjectRelationshipData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProjectRelationshipDataWithDefaults

`func NewProjectRelationshipDataWithDefaults() *ProjectRelationshipData`

NewProjectRelationshipDataWithDefaults instantiates a new ProjectRelationshipData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ProjectRelationshipData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ProjectRelationshipData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ProjectRelationshipData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ProjectRelationshipData) GetType() ProjectResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ProjectRelationshipData) GetTypeOk() (*ProjectResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ProjectRelationshipData) SetType(v ProjectResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


