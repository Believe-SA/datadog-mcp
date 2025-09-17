# ProjectsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]Project**](Project.md) | Projects response data | [optional] 

## Methods

### NewProjectsResponse

`func NewProjectsResponse() *ProjectsResponse`

NewProjectsResponse instantiates a new ProjectsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProjectsResponseWithDefaults

`func NewProjectsResponseWithDefaults() *ProjectsResponse`

NewProjectsResponseWithDefaults instantiates a new ProjectsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ProjectsResponse) GetData() []Project`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ProjectsResponse) GetDataOk() (*[]Project, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ProjectsResponse) SetData(v []Project)`

SetData sets Data field to given value.

### HasData

`func (o *ProjectsResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


