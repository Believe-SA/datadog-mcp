# RUMApplicationsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]RUMApplicationList**](RUMApplicationList.md) | RUM applications array response. | [optional] 

## Methods

### NewRUMApplicationsResponse

`func NewRUMApplicationsResponse() *RUMApplicationsResponse`

NewRUMApplicationsResponse instantiates a new RUMApplicationsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMApplicationsResponseWithDefaults

`func NewRUMApplicationsResponseWithDefaults() *RUMApplicationsResponse`

NewRUMApplicationsResponseWithDefaults instantiates a new RUMApplicationsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *RUMApplicationsResponse) GetData() []RUMApplicationList`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *RUMApplicationsResponse) GetDataOk() (*[]RUMApplicationList, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *RUMApplicationsResponse) SetData(v []RUMApplicationList)`

SetData sets Data field to given value.

### HasData

`func (o *RUMApplicationsResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


