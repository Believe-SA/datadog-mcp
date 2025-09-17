# IssuesSearchResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]IssuesSearchResult**](IssuesSearchResult.md) | Array of results matching the search query. | [optional] 
**Included** | Pointer to [**[]IssuesSearchResultIncluded**](IssuesSearchResultIncluded.md) | Array of resources related to the search results. | [optional] 

## Methods

### NewIssuesSearchResponse

`func NewIssuesSearchResponse() *IssuesSearchResponse`

NewIssuesSearchResponse instantiates a new IssuesSearchResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssuesSearchResponseWithDefaults

`func NewIssuesSearchResponseWithDefaults() *IssuesSearchResponse`

NewIssuesSearchResponseWithDefaults instantiates a new IssuesSearchResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IssuesSearchResponse) GetData() []IssuesSearchResult`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IssuesSearchResponse) GetDataOk() (*[]IssuesSearchResult, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IssuesSearchResponse) SetData(v []IssuesSearchResult)`

SetData sets Data field to given value.

### HasData

`func (o *IssuesSearchResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *IssuesSearchResponse) GetIncluded() []IssuesSearchResultIncluded`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IssuesSearchResponse) GetIncludedOk() (*[]IssuesSearchResultIncluded, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IssuesSearchResponse) SetIncluded(v []IssuesSearchResultIncluded)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IssuesSearchResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


