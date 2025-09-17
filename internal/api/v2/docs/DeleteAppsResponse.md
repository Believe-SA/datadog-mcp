# DeleteAppsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]DeleteAppsResponseDataItems**](DeleteAppsResponseDataItems.md) | An array of objects containing the IDs of the deleted apps. | [optional] 

## Methods

### NewDeleteAppsResponse

`func NewDeleteAppsResponse() *DeleteAppsResponse`

NewDeleteAppsResponse instantiates a new DeleteAppsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteAppsResponseWithDefaults

`func NewDeleteAppsResponseWithDefaults() *DeleteAppsResponse`

NewDeleteAppsResponseWithDefaults instantiates a new DeleteAppsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *DeleteAppsResponse) GetData() []DeleteAppsResponseDataItems`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *DeleteAppsResponse) GetDataOk() (*[]DeleteAppsResponseDataItems, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *DeleteAppsResponse) SetData(v []DeleteAppsResponseDataItems)`

SetData sets Data field to given value.

### HasData

`func (o *DeleteAppsResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


