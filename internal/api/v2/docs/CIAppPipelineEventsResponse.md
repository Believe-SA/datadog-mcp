# CIAppPipelineEventsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]CIAppPipelineEvent**](CIAppPipelineEvent.md) | Array of events matching the request. | [optional] 
**Links** | Pointer to [**CIAppResponseLinks**](CIAppResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**CIAppResponseMetadataWithPagination**](CIAppResponseMetadataWithPagination.md) |  | [optional] 

## Methods

### NewCIAppPipelineEventsResponse

`func NewCIAppPipelineEventsResponse() *CIAppPipelineEventsResponse`

NewCIAppPipelineEventsResponse instantiates a new CIAppPipelineEventsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelineEventsResponseWithDefaults

`func NewCIAppPipelineEventsResponseWithDefaults() *CIAppPipelineEventsResponse`

NewCIAppPipelineEventsResponseWithDefaults instantiates a new CIAppPipelineEventsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CIAppPipelineEventsResponse) GetData() []CIAppPipelineEvent`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CIAppPipelineEventsResponse) GetDataOk() (*[]CIAppPipelineEvent, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CIAppPipelineEventsResponse) SetData(v []CIAppPipelineEvent)`

SetData sets Data field to given value.

### HasData

`func (o *CIAppPipelineEventsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *CIAppPipelineEventsResponse) GetLinks() CIAppResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *CIAppPipelineEventsResponse) GetLinksOk() (*CIAppResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *CIAppPipelineEventsResponse) SetLinks(v CIAppResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *CIAppPipelineEventsResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *CIAppPipelineEventsResponse) GetMeta() CIAppResponseMetadataWithPagination`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *CIAppPipelineEventsResponse) GetMetaOk() (*CIAppResponseMetadataWithPagination, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *CIAppPipelineEventsResponse) SetMeta(v CIAppResponseMetadataWithPagination)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *CIAppPipelineEventsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


