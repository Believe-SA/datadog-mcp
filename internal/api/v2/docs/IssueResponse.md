# IssueResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**Issue**](Issue.md) |  | [optional] 
**Included** | Pointer to [**[]IssueIncluded**](IssueIncluded.md) | Array of resources related to the issue. | [optional] 

## Methods

### NewIssueResponse

`func NewIssueResponse() *IssueResponse`

NewIssueResponse instantiates a new IssueResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueResponseWithDefaults

`func NewIssueResponseWithDefaults() *IssueResponse`

NewIssueResponseWithDefaults instantiates a new IssueResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IssueResponse) GetData() Issue`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IssueResponse) GetDataOk() (*Issue, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IssueResponse) SetData(v Issue)`

SetData sets Data field to given value.

### HasData

`func (o *IssueResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *IssueResponse) GetIncluded() []IssueIncluded`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IssueResponse) GetIncludedOk() (*[]IssueIncluded, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IssueResponse) SetIncluded(v []IssueIncluded)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IssueResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


