# IncidentTodoAnonymousAssignee

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Icon** | **string** | URL for assignee&#39;s icon. | 
**Id** | **string** | Anonymous assignee&#39;s ID. | 
**Name** | **string** | Assignee&#39;s name. | 
**Source** | [**IncidentTodoAnonymousAssigneeSource**](IncidentTodoAnonymousAssigneeSource.md) |  | [default to SLACK]

## Methods

### NewIncidentTodoAnonymousAssignee

`func NewIncidentTodoAnonymousAssignee(icon string, id string, name string, source IncidentTodoAnonymousAssigneeSource, ) *IncidentTodoAnonymousAssignee`

NewIncidentTodoAnonymousAssignee instantiates a new IncidentTodoAnonymousAssignee object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTodoAnonymousAssigneeWithDefaults

`func NewIncidentTodoAnonymousAssigneeWithDefaults() *IncidentTodoAnonymousAssignee`

NewIncidentTodoAnonymousAssigneeWithDefaults instantiates a new IncidentTodoAnonymousAssignee object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIcon

`func (o *IncidentTodoAnonymousAssignee) GetIcon() string`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *IncidentTodoAnonymousAssignee) GetIconOk() (*string, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *IncidentTodoAnonymousAssignee) SetIcon(v string)`

SetIcon sets Icon field to given value.


### GetId

`func (o *IncidentTodoAnonymousAssignee) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentTodoAnonymousAssignee) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentTodoAnonymousAssignee) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *IncidentTodoAnonymousAssignee) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *IncidentTodoAnonymousAssignee) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *IncidentTodoAnonymousAssignee) SetName(v string)`

SetName sets Name field to given value.


### GetSource

`func (o *IncidentTodoAnonymousAssignee) GetSource() IncidentTodoAnonymousAssigneeSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *IncidentTodoAnonymousAssignee) GetSourceOk() (*IncidentTodoAnonymousAssigneeSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *IncidentTodoAnonymousAssignee) SetSource(v IncidentTodoAnonymousAssigneeSource)`

SetSource sets Source field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


