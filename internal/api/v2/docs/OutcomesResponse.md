# OutcomesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]OutcomesResponseDataItem**](OutcomesResponseDataItem.md) | List of rule outcomes. | [optional] 
**Included** | Pointer to [**[]OutcomesResponseIncludedItem**](OutcomesResponseIncludedItem.md) | Array of rule details. | [optional] 
**Links** | Pointer to [**OutcomesResponseLinks**](OutcomesResponseLinks.md) |  | [optional] 

## Methods

### NewOutcomesResponse

`func NewOutcomesResponse() *OutcomesResponse`

NewOutcomesResponse instantiates a new OutcomesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOutcomesResponseWithDefaults

`func NewOutcomesResponseWithDefaults() *OutcomesResponse`

NewOutcomesResponseWithDefaults instantiates a new OutcomesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *OutcomesResponse) GetData() []OutcomesResponseDataItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *OutcomesResponse) GetDataOk() (*[]OutcomesResponseDataItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *OutcomesResponse) SetData(v []OutcomesResponseDataItem)`

SetData sets Data field to given value.

### HasData

`func (o *OutcomesResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *OutcomesResponse) GetIncluded() []OutcomesResponseIncludedItem`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *OutcomesResponse) GetIncludedOk() (*[]OutcomesResponseIncludedItem, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *OutcomesResponse) SetIncluded(v []OutcomesResponseIncludedItem)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *OutcomesResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetLinks

`func (o *OutcomesResponse) GetLinks() OutcomesResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *OutcomesResponse) GetLinksOk() (*OutcomesResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *OutcomesResponse) SetLinks(v OutcomesResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *OutcomesResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


