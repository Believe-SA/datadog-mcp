# TeamsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]Team**](Team.md) | Teams response data | [optional] 
**Included** | Pointer to [**[]TeamIncluded**](TeamIncluded.md) | Resources related to the team | [optional] 
**Links** | Pointer to [**TeamsResponseLinks**](TeamsResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**TeamsResponseMeta**](TeamsResponseMeta.md) |  | [optional] 

## Methods

### NewTeamsResponse

`func NewTeamsResponse() *TeamsResponse`

NewTeamsResponse instantiates a new TeamsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamsResponseWithDefaults

`func NewTeamsResponseWithDefaults() *TeamsResponse`

NewTeamsResponseWithDefaults instantiates a new TeamsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *TeamsResponse) GetData() []Team`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *TeamsResponse) GetDataOk() (*[]Team, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *TeamsResponse) SetData(v []Team)`

SetData sets Data field to given value.

### HasData

`func (o *TeamsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *TeamsResponse) GetIncluded() []TeamIncluded`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *TeamsResponse) GetIncludedOk() (*[]TeamIncluded, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *TeamsResponse) SetIncluded(v []TeamIncluded)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *TeamsResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetLinks

`func (o *TeamsResponse) GetLinks() TeamsResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *TeamsResponse) GetLinksOk() (*TeamsResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *TeamsResponse) SetLinks(v TeamsResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *TeamsResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *TeamsResponse) GetMeta() TeamsResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *TeamsResponse) GetMetaOk() (*TeamsResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *TeamsResponse) SetMeta(v TeamsResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *TeamsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


