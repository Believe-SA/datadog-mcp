# IssueCase

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IssueCaseAttributes**](IssueCaseAttributes.md) |  | 
**Id** | **string** | Case identifier. | 
**Relationships** | Pointer to [**IssueCaseRelationships**](IssueCaseRelationships.md) |  | [optional] 
**Type** | [**IssueCaseResourceType**](IssueCaseResourceType.md) |  | 

## Methods

### NewIssueCase

`func NewIssueCase(attributes IssueCaseAttributes, id string, type_ IssueCaseResourceType, ) *IssueCase`

NewIssueCase instantiates a new IssueCase object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueCaseWithDefaults

`func NewIssueCaseWithDefaults() *IssueCase`

NewIssueCaseWithDefaults instantiates a new IssueCase object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IssueCase) GetAttributes() IssueCaseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IssueCase) GetAttributesOk() (*IssueCaseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IssueCase) SetAttributes(v IssueCaseAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IssueCase) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssueCase) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssueCase) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *IssueCase) GetRelationships() IssueCaseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *IssueCase) GetRelationshipsOk() (*IssueCaseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *IssueCase) SetRelationships(v IssueCaseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *IssueCase) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *IssueCase) GetType() IssueCaseResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssueCase) GetTypeOk() (*IssueCaseResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssueCase) SetType(v IssueCaseResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


