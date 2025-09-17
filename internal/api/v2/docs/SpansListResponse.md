# SpansListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]Span**](Span.md) | Array of spans matching the request. | [optional] 
**Links** | Pointer to [**SpansListResponseLinks**](SpansListResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**SpansListResponseMetadata**](SpansListResponseMetadata.md) |  | [optional] 

## Methods

### NewSpansListResponse

`func NewSpansListResponse() *SpansListResponse`

NewSpansListResponse instantiates a new SpansListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansListResponseWithDefaults

`func NewSpansListResponseWithDefaults() *SpansListResponse`

NewSpansListResponseWithDefaults instantiates a new SpansListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *SpansListResponse) GetData() []Span`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *SpansListResponse) GetDataOk() (*[]Span, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *SpansListResponse) SetData(v []Span)`

SetData sets Data field to given value.

### HasData

`func (o *SpansListResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *SpansListResponse) GetLinks() SpansListResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *SpansListResponse) GetLinksOk() (*SpansListResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *SpansListResponse) SetLinks(v SpansListResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *SpansListResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *SpansListResponse) GetMeta() SpansListResponseMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *SpansListResponse) GetMetaOk() (*SpansListResponseMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *SpansListResponse) SetMeta(v SpansListResponseMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *SpansListResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


