# FastlyServicesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]FastlyServiceData**](FastlyServiceData.md) | The JSON:API data schema. | [optional] 

## Methods

### NewFastlyServicesResponse

`func NewFastlyServicesResponse() *FastlyServicesResponse`

NewFastlyServicesResponse instantiates a new FastlyServicesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyServicesResponseWithDefaults

`func NewFastlyServicesResponseWithDefaults() *FastlyServicesResponse`

NewFastlyServicesResponseWithDefaults instantiates a new FastlyServicesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *FastlyServicesResponse) GetData() []FastlyServiceData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *FastlyServicesResponse) GetDataOk() (*[]FastlyServiceData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *FastlyServicesResponse) SetData(v []FastlyServiceData)`

SetData sets Data field to given value.

### HasData

`func (o *FastlyServicesResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


