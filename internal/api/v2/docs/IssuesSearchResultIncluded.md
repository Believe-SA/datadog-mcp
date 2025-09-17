# IssuesSearchResultIncluded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IssueTeamAttributes**](IssueTeamAttributes.md) |  | 
**Id** | **string** | Team identifier. | 
**Relationships** | Pointer to [**CaseRelationships**](CaseRelationships.md) |  | [optional] 
**Type** | [**IssueTeamType**](IssueTeamType.md) |  | 

## Methods

### NewIssuesSearchResultIncluded

`func NewIssuesSearchResultIncluded(attributes IssueTeamAttributes, id string, type_ IssueTeamType, ) *IssuesSearchResultIncluded`

NewIssuesSearchResultIncluded instantiates a new IssuesSearchResultIncluded object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssuesSearchResultIncludedWithDefaults

`func NewIssuesSearchResultIncludedWithDefaults() *IssuesSearchResultIncluded`

NewIssuesSearchResultIncludedWithDefaults instantiates a new IssuesSearchResultIncluded object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IssuesSearchResultIncluded) GetAttributes() IssueTeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IssuesSearchResultIncluded) GetAttributesOk() (*IssueTeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IssuesSearchResultIncluded) SetAttributes(v IssueTeamAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IssuesSearchResultIncluded) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssuesSearchResultIncluded) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssuesSearchResultIncluded) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *IssuesSearchResultIncluded) GetRelationships() CaseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *IssuesSearchResultIncluded) GetRelationshipsOk() (*CaseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *IssuesSearchResultIncluded) SetRelationships(v CaseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *IssuesSearchResultIncluded) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *IssuesSearchResultIncluded) GetType() IssueTeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssuesSearchResultIncluded) GetTypeOk() (*IssueTeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssuesSearchResultIncluded) SetType(v IssueTeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


