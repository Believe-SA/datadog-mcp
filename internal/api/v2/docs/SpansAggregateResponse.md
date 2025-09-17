# SpansAggregateResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]SpansAggregateBucket**](SpansAggregateBucket.md) | The list of matching buckets, one item per bucket. | [optional] 
**Meta** | Pointer to [**SpansAggregateResponseMetadata**](SpansAggregateResponseMetadata.md) |  | [optional] 

## Methods

### NewSpansAggregateResponse

`func NewSpansAggregateResponse() *SpansAggregateResponse`

NewSpansAggregateResponse instantiates a new SpansAggregateResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansAggregateResponseWithDefaults

`func NewSpansAggregateResponseWithDefaults() *SpansAggregateResponse`

NewSpansAggregateResponseWithDefaults instantiates a new SpansAggregateResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *SpansAggregateResponse) GetData() []SpansAggregateBucket`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *SpansAggregateResponse) GetDataOk() (*[]SpansAggregateBucket, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *SpansAggregateResponse) SetData(v []SpansAggregateBucket)`

SetData sets Data field to given value.

### HasData

`func (o *SpansAggregateResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *SpansAggregateResponse) GetMeta() SpansAggregateResponseMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *SpansAggregateResponse) GetMetaOk() (*SpansAggregateResponseMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *SpansAggregateResponse) SetMeta(v SpansAggregateResponseMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *SpansAggregateResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


