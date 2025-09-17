# IncidentTodoListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]IncidentTodoResponseData**](IncidentTodoResponseData.md) | An array of incident todos. | 
**Included** | Pointer to [**[]User**](User.md) | Included related resources that the user requested. | [optional] [readonly] 
**Meta** | Pointer to [**IncidentResponseMeta**](IncidentResponseMeta.md) |  | [optional] 

## Methods

### NewIncidentTodoListResponse

`func NewIncidentTodoListResponse(data []IncidentTodoResponseData, ) *IncidentTodoListResponse`

NewIncidentTodoListResponse instantiates a new IncidentTodoListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTodoListResponseWithDefaults

`func NewIncidentTodoListResponseWithDefaults() *IncidentTodoListResponse`

NewIncidentTodoListResponseWithDefaults instantiates a new IncidentTodoListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentTodoListResponse) GetData() []IncidentTodoResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentTodoListResponse) GetDataOk() (*[]IncidentTodoResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentTodoListResponse) SetData(v []IncidentTodoResponseData)`

SetData sets Data field to given value.


### GetIncluded

`func (o *IncidentTodoListResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IncidentTodoListResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IncidentTodoListResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IncidentTodoListResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *IncidentTodoListResponse) GetMeta() IncidentResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *IncidentTodoListResponse) GetMetaOk() (*IncidentResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *IncidentTodoListResponse) SetMeta(v IncidentResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *IncidentTodoListResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


