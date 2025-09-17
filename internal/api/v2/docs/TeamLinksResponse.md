# TeamLinksResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]TeamLink**](TeamLink.md) | Team links response data | [optional] 

## Methods

### NewTeamLinksResponse

`func NewTeamLinksResponse() *TeamLinksResponse`

NewTeamLinksResponse instantiates a new TeamLinksResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamLinksResponseWithDefaults

`func NewTeamLinksResponseWithDefaults() *TeamLinksResponse`

NewTeamLinksResponseWithDefaults instantiates a new TeamLinksResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *TeamLinksResponse) GetData() []TeamLink`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *TeamLinksResponse) GetDataOk() (*[]TeamLink, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *TeamLinksResponse) SetData(v []TeamLink)`

SetData sets Data field to given value.

### HasData

`func (o *TeamLinksResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


