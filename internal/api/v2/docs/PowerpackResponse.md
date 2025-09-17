# PowerpackResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**PowerpackData**](PowerpackData.md) |  | [optional] 
**Included** | Pointer to [**[]User**](User.md) | Array of objects related to the users. | [optional] 

## Methods

### NewPowerpackResponse

`func NewPowerpackResponse() *PowerpackResponse`

NewPowerpackResponse instantiates a new PowerpackResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPowerpackResponseWithDefaults

`func NewPowerpackResponseWithDefaults() *PowerpackResponse`

NewPowerpackResponseWithDefaults instantiates a new PowerpackResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *PowerpackResponse) GetData() PowerpackData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *PowerpackResponse) GetDataOk() (*PowerpackData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *PowerpackResponse) SetData(v PowerpackData)`

SetData sets Data field to given value.

### HasData

`func (o *PowerpackResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *PowerpackResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *PowerpackResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *PowerpackResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *PowerpackResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


