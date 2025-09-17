# EventsListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]EventResponse**](EventResponse.md) | An array of events matching the request. | [optional] 
**Links** | Pointer to [**EventsListResponseLinks**](EventsListResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**EventsResponseMetadata**](EventsResponseMetadata.md) |  | [optional] 

## Methods

### NewEventsListResponse

`func NewEventsListResponse() *EventsListResponse`

NewEventsListResponse instantiates a new EventsListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsListResponseWithDefaults

`func NewEventsListResponseWithDefaults() *EventsListResponse`

NewEventsListResponseWithDefaults instantiates a new EventsListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *EventsListResponse) GetData() []EventResponse`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *EventsListResponse) GetDataOk() (*[]EventResponse, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *EventsListResponse) SetData(v []EventResponse)`

SetData sets Data field to given value.

### HasData

`func (o *EventsListResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *EventsListResponse) GetLinks() EventsListResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EventsListResponse) GetLinksOk() (*EventsListResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EventsListResponse) SetLinks(v EventsListResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EventsListResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *EventsListResponse) GetMeta() EventsResponseMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *EventsListResponse) GetMetaOk() (*EventsResponseMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *EventsListResponse) SetMeta(v EventsResponseMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *EventsListResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


