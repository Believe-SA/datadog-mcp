# ListPowerpacksResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]PowerpackData**](PowerpackData.md) | List of powerpack definitions. | [optional] 
**Included** | Pointer to [**[]User**](User.md) | Array of objects related to the users. | [optional] 
**Links** | Pointer to [**PowerpackResponseLinks**](PowerpackResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**PowerpacksResponseMeta**](PowerpacksResponseMeta.md) |  | [optional] 

## Methods

### NewListPowerpacksResponse

`func NewListPowerpacksResponse() *ListPowerpacksResponse`

NewListPowerpacksResponse instantiates a new ListPowerpacksResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListPowerpacksResponseWithDefaults

`func NewListPowerpacksResponseWithDefaults() *ListPowerpacksResponse`

NewListPowerpacksResponseWithDefaults instantiates a new ListPowerpacksResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListPowerpacksResponse) GetData() []PowerpackData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListPowerpacksResponse) GetDataOk() (*[]PowerpackData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListPowerpacksResponse) SetData(v []PowerpackData)`

SetData sets Data field to given value.

### HasData

`func (o *ListPowerpacksResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *ListPowerpacksResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *ListPowerpacksResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *ListPowerpacksResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *ListPowerpacksResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetLinks

`func (o *ListPowerpacksResponse) GetLinks() PowerpackResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListPowerpacksResponse) GetLinksOk() (*PowerpackResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListPowerpacksResponse) SetLinks(v PowerpackResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListPowerpacksResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *ListPowerpacksResponse) GetMeta() PowerpacksResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListPowerpacksResponse) GetMetaOk() (*PowerpacksResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListPowerpacksResponse) SetMeta(v PowerpacksResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListPowerpacksResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


