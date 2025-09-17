# IssueUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IssueUserAttributes**](IssueUserAttributes.md) |  | 
**Id** | **string** | User identifier. | 
**Type** | [**IssueUserType**](IssueUserType.md) |  | 

## Methods

### NewIssueUser

`func NewIssueUser(attributes IssueUserAttributes, id string, type_ IssueUserType, ) *IssueUser`

NewIssueUser instantiates a new IssueUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueUserWithDefaults

`func NewIssueUserWithDefaults() *IssueUser`

NewIssueUserWithDefaults instantiates a new IssueUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IssueUser) GetAttributes() IssueUserAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IssueUser) GetAttributesOk() (*IssueUserAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IssueUser) SetAttributes(v IssueUserAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IssueUser) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssueUser) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssueUser) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *IssueUser) GetType() IssueUserType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssueUser) GetTypeOk() (*IssueUserType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssueUser) SetType(v IssueUserType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


