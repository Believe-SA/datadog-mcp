# IncidentTypeListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]IncidentTypeObject**](IncidentTypeObject.md) | An array of incident type objects. | 

## Methods

### NewIncidentTypeListResponse

`func NewIncidentTypeListResponse(data []IncidentTypeObject, ) *IncidentTypeListResponse`

NewIncidentTypeListResponse instantiates a new IncidentTypeListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTypeListResponseWithDefaults

`func NewIncidentTypeListResponseWithDefaults() *IncidentTypeListResponse`

NewIncidentTypeListResponseWithDefaults instantiates a new IncidentTypeListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentTypeListResponse) GetData() []IncidentTypeObject`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentTypeListResponse) GetDataOk() (*[]IncidentTypeObject, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentTypeListResponse) SetData(v []IncidentTypeObject)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


