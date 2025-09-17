# SpansMetricsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]SpansMetricResponseData**](SpansMetricResponseData.md) | A list of span-based metric objects. | [optional] 

## Methods

### NewSpansMetricsResponse

`func NewSpansMetricsResponse() *SpansMetricsResponse`

NewSpansMetricsResponse instantiates a new SpansMetricsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricsResponseWithDefaults

`func NewSpansMetricsResponseWithDefaults() *SpansMetricsResponse`

NewSpansMetricsResponseWithDefaults instantiates a new SpansMetricsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *SpansMetricsResponse) GetData() []SpansMetricResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *SpansMetricsResponse) GetDataOk() (*[]SpansMetricResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *SpansMetricsResponse) SetData(v []SpansMetricResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *SpansMetricsResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


