# IssueTeam

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IssueTeamAttributes**](IssueTeamAttributes.md) |  | 
**Id** | **string** | Team identifier. | 
**Type** | [**IssueTeamType**](IssueTeamType.md) |  | 

## Methods

### NewIssueTeam

`func NewIssueTeam(attributes IssueTeamAttributes, id string, type_ IssueTeamType, ) *IssueTeam`

NewIssueTeam instantiates a new IssueTeam object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueTeamWithDefaults

`func NewIssueTeamWithDefaults() *IssueTeam`

NewIssueTeamWithDefaults instantiates a new IssueTeam object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IssueTeam) GetAttributes() IssueTeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IssueTeam) GetAttributesOk() (*IssueTeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IssueTeam) SetAttributes(v IssueTeamAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IssueTeam) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssueTeam) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssueTeam) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *IssueTeam) GetType() IssueTeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssueTeam) GetTypeOk() (*IssueTeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssueTeam) SetType(v IssueTeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


