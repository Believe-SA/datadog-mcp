# IncidentTodoResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**IncidentTodoResponseData**](IncidentTodoResponseData.md) |  | 
**Included** | Pointer to [**[]User**](User.md) | Included related resources that the user requested. | [optional] [readonly] 

## Methods

### NewIncidentTodoResponse

`func NewIncidentTodoResponse(data IncidentTodoResponseData, ) *IncidentTodoResponse`

NewIncidentTodoResponse instantiates a new IncidentTodoResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTodoResponseWithDefaults

`func NewIncidentTodoResponseWithDefaults() *IncidentTodoResponse`

NewIncidentTodoResponseWithDefaults instantiates a new IncidentTodoResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentTodoResponse) GetData() IncidentTodoResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentTodoResponse) GetDataOk() (*IncidentTodoResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentTodoResponse) SetData(v IncidentTodoResponseData)`

SetData sets Data field to given value.


### GetIncluded

`func (o *IncidentTodoResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IncidentTodoResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IncidentTodoResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IncidentTodoResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


