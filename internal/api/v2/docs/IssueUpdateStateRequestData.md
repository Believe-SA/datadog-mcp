# IssueUpdateStateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IssueUpdateStateRequestDataAttributes**](IssueUpdateStateRequestDataAttributes.md) |  | 
**Id** | **string** | Issue identifier. | 
**Type** | [**IssueUpdateStateRequestDataType**](IssueUpdateStateRequestDataType.md) |  | 

## Methods

### NewIssueUpdateStateRequestData

`func NewIssueUpdateStateRequestData(attributes IssueUpdateStateRequestDataAttributes, id string, type_ IssueUpdateStateRequestDataType, ) *IssueUpdateStateRequestData`

NewIssueUpdateStateRequestData instantiates a new IssueUpdateStateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueUpdateStateRequestDataWithDefaults

`func NewIssueUpdateStateRequestDataWithDefaults() *IssueUpdateStateRequestData`

NewIssueUpdateStateRequestDataWithDefaults instantiates a new IssueUpdateStateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IssueUpdateStateRequestData) GetAttributes() IssueUpdateStateRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IssueUpdateStateRequestData) GetAttributesOk() (*IssueUpdateStateRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IssueUpdateStateRequestData) SetAttributes(v IssueUpdateStateRequestDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IssueUpdateStateRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssueUpdateStateRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssueUpdateStateRequestData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *IssueUpdateStateRequestData) GetType() IssueUpdateStateRequestDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssueUpdateStateRequestData) GetTypeOk() (*IssueUpdateStateRequestDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssueUpdateStateRequestData) SetType(v IssueUpdateStateRequestDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


