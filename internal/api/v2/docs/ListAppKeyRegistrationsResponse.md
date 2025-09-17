# ListAppKeyRegistrationsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]AppKeyRegistrationData**](AppKeyRegistrationData.md) | An array of app key registrations. | [optional] 
**Meta** | Pointer to [**ListAppKeyRegistrationsResponseMeta**](ListAppKeyRegistrationsResponseMeta.md) |  | [optional] 

## Methods

### NewListAppKeyRegistrationsResponse

`func NewListAppKeyRegistrationsResponse() *ListAppKeyRegistrationsResponse`

NewListAppKeyRegistrationsResponse instantiates a new ListAppKeyRegistrationsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAppKeyRegistrationsResponseWithDefaults

`func NewListAppKeyRegistrationsResponseWithDefaults() *ListAppKeyRegistrationsResponse`

NewListAppKeyRegistrationsResponseWithDefaults instantiates a new ListAppKeyRegistrationsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListAppKeyRegistrationsResponse) GetData() []AppKeyRegistrationData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListAppKeyRegistrationsResponse) GetDataOk() (*[]AppKeyRegistrationData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListAppKeyRegistrationsResponse) SetData(v []AppKeyRegistrationData)`

SetData sets Data field to given value.

### HasData

`func (o *ListAppKeyRegistrationsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *ListAppKeyRegistrationsResponse) GetMeta() ListAppKeyRegistrationsResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListAppKeyRegistrationsResponse) GetMetaOk() (*ListAppKeyRegistrationsResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListAppKeyRegistrationsResponse) SetMeta(v ListAppKeyRegistrationsResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListAppKeyRegistrationsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


