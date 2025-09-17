# ListRulesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]ListRulesResponseDataItem**](ListRulesResponseDataItem.md) | Array of rule details. | [optional] 
**Links** | Pointer to [**ListRulesResponseLinks**](ListRulesResponseLinks.md) |  | [optional] 

## Methods

### NewListRulesResponse

`func NewListRulesResponse() *ListRulesResponse`

NewListRulesResponse instantiates a new ListRulesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListRulesResponseWithDefaults

`func NewListRulesResponseWithDefaults() *ListRulesResponse`

NewListRulesResponseWithDefaults instantiates a new ListRulesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListRulesResponse) GetData() []ListRulesResponseDataItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListRulesResponse) GetDataOk() (*[]ListRulesResponseDataItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListRulesResponse) SetData(v []ListRulesResponseDataItem)`

SetData sets Data field to given value.

### HasData

`func (o *ListRulesResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *ListRulesResponse) GetLinks() ListRulesResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListRulesResponse) GetLinksOk() (*ListRulesResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListRulesResponse) SetLinks(v ListRulesResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListRulesResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


