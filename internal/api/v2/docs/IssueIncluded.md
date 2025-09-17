# IssueIncluded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IssueTeamAttributes**](IssueTeamAttributes.md) |  | 
**Id** | **string** | Team identifier. | 
**Relationships** | Pointer to [**IssueCaseRelationships**](IssueCaseRelationships.md) |  | [optional] 
**Type** | [**IssueTeamType**](IssueTeamType.md) |  | 

## Methods

### NewIssueIncluded

`func NewIssueIncluded(attributes IssueTeamAttributes, id string, type_ IssueTeamType, ) *IssueIncluded`

NewIssueIncluded instantiates a new IssueIncluded object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueIncludedWithDefaults

`func NewIssueIncludedWithDefaults() *IssueIncluded`

NewIssueIncludedWithDefaults instantiates a new IssueIncluded object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IssueIncluded) GetAttributes() IssueTeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IssueIncluded) GetAttributesOk() (*IssueTeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IssueIncluded) SetAttributes(v IssueTeamAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IssueIncluded) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssueIncluded) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssueIncluded) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *IssueIncluded) GetRelationships() IssueCaseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *IssueIncluded) GetRelationshipsOk() (*IssueCaseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *IssueIncluded) SetRelationships(v IssueCaseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *IssueIncluded) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *IssueIncluded) GetType() IssueTeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssueIncluded) GetTypeOk() (*IssueTeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssueIncluded) SetType(v IssueTeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


