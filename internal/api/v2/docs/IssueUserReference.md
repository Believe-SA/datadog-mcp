# IssueUserReference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | User identifier. | 
**Type** | [**IssueUserType**](IssueUserType.md) |  | 

## Methods

### NewIssueUserReference

`func NewIssueUserReference(id string, type_ IssueUserType, ) *IssueUserReference`

NewIssueUserReference instantiates a new IssueUserReference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueUserReferenceWithDefaults

`func NewIssueUserReferenceWithDefaults() *IssueUserReference`

NewIssueUserReferenceWithDefaults instantiates a new IssueUserReference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *IssueUserReference) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssueUserReference) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssueUserReference) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *IssueUserReference) GetType() IssueUserType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssueUserReference) GetTypeOk() (*IssueUserType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssueUserReference) SetType(v IssueUserType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


