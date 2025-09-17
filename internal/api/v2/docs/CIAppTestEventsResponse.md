# CIAppTestEventsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]CIAppTestEvent**](CIAppTestEvent.md) | Array of events matching the request. | [optional] 
**Links** | Pointer to [**CIAppResponseLinks**](CIAppResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**CIAppResponseMetadataWithPagination**](CIAppResponseMetadataWithPagination.md) |  | [optional] 

## Methods

### NewCIAppTestEventsResponse

`func NewCIAppTestEventsResponse() *CIAppTestEventsResponse`

NewCIAppTestEventsResponse instantiates a new CIAppTestEventsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppTestEventsResponseWithDefaults

`func NewCIAppTestEventsResponseWithDefaults() *CIAppTestEventsResponse`

NewCIAppTestEventsResponseWithDefaults instantiates a new CIAppTestEventsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CIAppTestEventsResponse) GetData() []CIAppTestEvent`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CIAppTestEventsResponse) GetDataOk() (*[]CIAppTestEvent, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CIAppTestEventsResponse) SetData(v []CIAppTestEvent)`

SetData sets Data field to given value.

### HasData

`func (o *CIAppTestEventsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *CIAppTestEventsResponse) GetLinks() CIAppResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *CIAppTestEventsResponse) GetLinksOk() (*CIAppResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *CIAppTestEventsResponse) SetLinks(v CIAppResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *CIAppTestEventsResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *CIAppTestEventsResponse) GetMeta() CIAppResponseMetadataWithPagination`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *CIAppTestEventsResponse) GetMetaOk() (*CIAppResponseMetadataWithPagination, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *CIAppTestEventsResponse) SetMeta(v CIAppResponseMetadataWithPagination)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *CIAppTestEventsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


