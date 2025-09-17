# RumMetricsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]RumMetricResponseData**](RumMetricResponseData.md) | A list of rum-based metric objects. | [optional] 

## Methods

### NewRumMetricsResponse

`func NewRumMetricsResponse() *RumMetricsResponse`

NewRumMetricsResponse instantiates a new RumMetricsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricsResponseWithDefaults

`func NewRumMetricsResponseWithDefaults() *RumMetricsResponse`

NewRumMetricsResponseWithDefaults instantiates a new RumMetricsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *RumMetricsResponse) GetData() []RumMetricResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *RumMetricsResponse) GetDataOk() (*[]RumMetricResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *RumMetricsResponse) SetData(v []RumMetricResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *RumMetricsResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


