# IssuesSearchRequestDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **int64** | Start date (inclusive) of the query in milliseconds since the Unix epoch. | 
**OrderBy** | Pointer to [**IssuesSearchRequestDataAttributesOrderBy**](IssuesSearchRequestDataAttributesOrderBy.md) |  | [optional] 
**Persona** | Pointer to [**IssuesSearchRequestDataAttributesPersona**](IssuesSearchRequestDataAttributesPersona.md) |  | [optional] 
**Query** | **string** | Search query following the event search syntax. | 
**To** | **int64** | End date (exclusive) of the query in milliseconds since the Unix epoch. | 
**Track** | Pointer to [**IssuesSearchRequestDataAttributesTrack**](IssuesSearchRequestDataAttributesTrack.md) |  | [optional] 

## Methods

### NewIssuesSearchRequestDataAttributes

`func NewIssuesSearchRequestDataAttributes(from int64, query string, to int64, ) *IssuesSearchRequestDataAttributes`

NewIssuesSearchRequestDataAttributes instantiates a new IssuesSearchRequestDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssuesSearchRequestDataAttributesWithDefaults

`func NewIssuesSearchRequestDataAttributesWithDefaults() *IssuesSearchRequestDataAttributes`

NewIssuesSearchRequestDataAttributesWithDefaults instantiates a new IssuesSearchRequestDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *IssuesSearchRequestDataAttributes) GetFrom() int64`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *IssuesSearchRequestDataAttributes) GetFromOk() (*int64, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *IssuesSearchRequestDataAttributes) SetFrom(v int64)`

SetFrom sets From field to given value.


### GetOrderBy

`func (o *IssuesSearchRequestDataAttributes) GetOrderBy() IssuesSearchRequestDataAttributesOrderBy`

GetOrderBy returns the OrderBy field if non-nil, zero value otherwise.

### GetOrderByOk

`func (o *IssuesSearchRequestDataAttributes) GetOrderByOk() (*IssuesSearchRequestDataAttributesOrderBy, bool)`

GetOrderByOk returns a tuple with the OrderBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderBy

`func (o *IssuesSearchRequestDataAttributes) SetOrderBy(v IssuesSearchRequestDataAttributesOrderBy)`

SetOrderBy sets OrderBy field to given value.

### HasOrderBy

`func (o *IssuesSearchRequestDataAttributes) HasOrderBy() bool`

HasOrderBy returns a boolean if a field has been set.

### GetPersona

`func (o *IssuesSearchRequestDataAttributes) GetPersona() IssuesSearchRequestDataAttributesPersona`

GetPersona returns the Persona field if non-nil, zero value otherwise.

### GetPersonaOk

`func (o *IssuesSearchRequestDataAttributes) GetPersonaOk() (*IssuesSearchRequestDataAttributesPersona, bool)`

GetPersonaOk returns a tuple with the Persona field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersona

`func (o *IssuesSearchRequestDataAttributes) SetPersona(v IssuesSearchRequestDataAttributesPersona)`

SetPersona sets Persona field to given value.

### HasPersona

`func (o *IssuesSearchRequestDataAttributes) HasPersona() bool`

HasPersona returns a boolean if a field has been set.

### GetQuery

`func (o *IssuesSearchRequestDataAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *IssuesSearchRequestDataAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *IssuesSearchRequestDataAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetTo

`func (o *IssuesSearchRequestDataAttributes) GetTo() int64`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *IssuesSearchRequestDataAttributes) GetToOk() (*int64, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *IssuesSearchRequestDataAttributes) SetTo(v int64)`

SetTo sets To field to given value.


### GetTrack

`func (o *IssuesSearchRequestDataAttributes) GetTrack() IssuesSearchRequestDataAttributesTrack`

GetTrack returns the Track field if non-nil, zero value otherwise.

### GetTrackOk

`func (o *IssuesSearchRequestDataAttributes) GetTrackOk() (*IssuesSearchRequestDataAttributesTrack, bool)`

GetTrackOk returns a tuple with the Track field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrack

`func (o *IssuesSearchRequestDataAttributes) SetTrack(v IssuesSearchRequestDataAttributesTrack)`

SetTrack sets Track field to given value.

### HasTrack

`func (o *IssuesSearchRequestDataAttributes) HasTrack() bool`

HasTrack returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


