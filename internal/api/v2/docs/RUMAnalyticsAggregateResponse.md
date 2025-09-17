# RUMAnalyticsAggregateResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**RUMAggregationBucketsResponse**](RUMAggregationBucketsResponse.md) |  | [optional] 
**Links** | Pointer to [**RUMResponseLinks**](RUMResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**RUMResponseMetadata**](RUMResponseMetadata.md) |  | [optional] 

## Methods

### NewRUMAnalyticsAggregateResponse

`func NewRUMAnalyticsAggregateResponse() *RUMAnalyticsAggregateResponse`

NewRUMAnalyticsAggregateResponse instantiates a new RUMAnalyticsAggregateResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMAnalyticsAggregateResponseWithDefaults

`func NewRUMAnalyticsAggregateResponseWithDefaults() *RUMAnalyticsAggregateResponse`

NewRUMAnalyticsAggregateResponseWithDefaults instantiates a new RUMAnalyticsAggregateResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *RUMAnalyticsAggregateResponse) GetData() RUMAggregationBucketsResponse`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *RUMAnalyticsAggregateResponse) GetDataOk() (*RUMAggregationBucketsResponse, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *RUMAnalyticsAggregateResponse) SetData(v RUMAggregationBucketsResponse)`

SetData sets Data field to given value.

### HasData

`func (o *RUMAnalyticsAggregateResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *RUMAnalyticsAggregateResponse) GetLinks() RUMResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *RUMAnalyticsAggregateResponse) GetLinksOk() (*RUMResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *RUMAnalyticsAggregateResponse) SetLinks(v RUMResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *RUMAnalyticsAggregateResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *RUMAnalyticsAggregateResponse) GetMeta() RUMResponseMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *RUMAnalyticsAggregateResponse) GetMetaOk() (*RUMResponseMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *RUMAnalyticsAggregateResponse) SetMeta(v RUMResponseMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *RUMAnalyticsAggregateResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


