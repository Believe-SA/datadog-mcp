# DeleteAppsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]DeleteAppsRequestDataItems**](DeleteAppsRequestDataItems.md) | An array of objects containing the IDs of the apps to delete. | [optional] 

## Methods

### NewDeleteAppsRequest

`func NewDeleteAppsRequest() *DeleteAppsRequest`

NewDeleteAppsRequest instantiates a new DeleteAppsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteAppsRequestWithDefaults

`func NewDeleteAppsRequestWithDefaults() *DeleteAppsRequest`

NewDeleteAppsRequestWithDefaults instantiates a new DeleteAppsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *DeleteAppsRequest) GetData() []DeleteAppsRequestDataItems`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *DeleteAppsRequest) GetDataOk() (*[]DeleteAppsRequestDataItems, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *DeleteAppsRequest) SetData(v []DeleteAppsRequestDataItems)`

SetData sets Data field to given value.

### HasData

`func (o *DeleteAppsRequest) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


