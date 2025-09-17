# CIAppPipelinesAnalyticsAggregateResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**CIAppPipelinesAggregationBucketsResponse**](CIAppPipelinesAggregationBucketsResponse.md) |  | [optional] 
**Links** | Pointer to [**CIAppResponseLinks**](CIAppResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**CIAppResponseMetadata**](CIAppResponseMetadata.md) |  | [optional] 

## Methods

### NewCIAppPipelinesAnalyticsAggregateResponse

`func NewCIAppPipelinesAnalyticsAggregateResponse() *CIAppPipelinesAnalyticsAggregateResponse`

NewCIAppPipelinesAnalyticsAggregateResponse instantiates a new CIAppPipelinesAnalyticsAggregateResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelinesAnalyticsAggregateResponseWithDefaults

`func NewCIAppPipelinesAnalyticsAggregateResponseWithDefaults() *CIAppPipelinesAnalyticsAggregateResponse`

NewCIAppPipelinesAnalyticsAggregateResponseWithDefaults instantiates a new CIAppPipelinesAnalyticsAggregateResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CIAppPipelinesAnalyticsAggregateResponse) GetData() CIAppPipelinesAggregationBucketsResponse`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CIAppPipelinesAnalyticsAggregateResponse) GetDataOk() (*CIAppPipelinesAggregationBucketsResponse, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CIAppPipelinesAnalyticsAggregateResponse) SetData(v CIAppPipelinesAggregationBucketsResponse)`

SetData sets Data field to given value.

### HasData

`func (o *CIAppPipelinesAnalyticsAggregateResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *CIAppPipelinesAnalyticsAggregateResponse) GetLinks() CIAppResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *CIAppPipelinesAnalyticsAggregateResponse) GetLinksOk() (*CIAppResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *CIAppPipelinesAnalyticsAggregateResponse) SetLinks(v CIAppResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *CIAppPipelinesAnalyticsAggregateResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *CIAppPipelinesAnalyticsAggregateResponse) GetMeta() CIAppResponseMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *CIAppPipelinesAnalyticsAggregateResponse) GetMetaOk() (*CIAppResponseMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *CIAppPipelinesAnalyticsAggregateResponse) SetMeta(v CIAppResponseMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *CIAppPipelinesAnalyticsAggregateResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


