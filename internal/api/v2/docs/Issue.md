# Issue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IssueAttributes**](IssueAttributes.md) |  | 
**Id** | **string** | Issue identifier. | 
**Relationships** | Pointer to [**IssueRelationships**](IssueRelationships.md) |  | [optional] 
**Type** | [**IssueType**](IssueType.md) |  | 

## Methods

### NewIssue

`func NewIssue(attributes IssueAttributes, id string, type_ IssueType, ) *Issue`

NewIssue instantiates a new Issue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueWithDefaults

`func NewIssueWithDefaults() *Issue`

NewIssueWithDefaults instantiates a new Issue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Issue) GetAttributes() IssueAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Issue) GetAttributesOk() (*IssueAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Issue) SetAttributes(v IssueAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *Issue) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Issue) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Issue) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *Issue) GetRelationships() IssueRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *Issue) GetRelationshipsOk() (*IssueRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *Issue) SetRelationships(v IssueRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *Issue) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *Issue) GetType() IssueType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Issue) GetTypeOk() (*IssueType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Issue) SetType(v IssueType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


