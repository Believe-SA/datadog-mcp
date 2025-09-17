# IssuesSearchResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IssuesSearchResultAttributes**](IssuesSearchResultAttributes.md) |  | 
**Id** | **string** | Search result identifier (matches the nested issue&#39;s identifier). | 
**Relationships** | Pointer to [**IssuesSearchResultRelationships**](IssuesSearchResultRelationships.md) |  | [optional] 
**Type** | [**IssuesSearchResultType**](IssuesSearchResultType.md) |  | 

## Methods

### NewIssuesSearchResult

`func NewIssuesSearchResult(attributes IssuesSearchResultAttributes, id string, type_ IssuesSearchResultType, ) *IssuesSearchResult`

NewIssuesSearchResult instantiates a new IssuesSearchResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssuesSearchResultWithDefaults

`func NewIssuesSearchResultWithDefaults() *IssuesSearchResult`

NewIssuesSearchResultWithDefaults instantiates a new IssuesSearchResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IssuesSearchResult) GetAttributes() IssuesSearchResultAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IssuesSearchResult) GetAttributesOk() (*IssuesSearchResultAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IssuesSearchResult) SetAttributes(v IssuesSearchResultAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IssuesSearchResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssuesSearchResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssuesSearchResult) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *IssuesSearchResult) GetRelationships() IssuesSearchResultRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *IssuesSearchResult) GetRelationshipsOk() (*IssuesSearchResultRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *IssuesSearchResult) SetRelationships(v IssuesSearchResultRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *IssuesSearchResult) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *IssuesSearchResult) GetType() IssuesSearchResultType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssuesSearchResult) GetTypeOk() (*IssuesSearchResultType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssuesSearchResult) SetType(v IssuesSearchResultType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


