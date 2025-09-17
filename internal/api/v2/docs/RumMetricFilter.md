# RumMetricFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | **string** | The search query - following the RUM search syntax. | [default to "*"]

## Methods

### NewRumMetricFilter

`func NewRumMetricFilter(query string, ) *RumMetricFilter`

NewRumMetricFilter instantiates a new RumMetricFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricFilterWithDefaults

`func NewRumMetricFilterWithDefaults() *RumMetricFilter`

NewRumMetricFilterWithDefaults instantiates a new RumMetricFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *RumMetricFilter) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *RumMetricFilter) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *RumMetricFilter) SetQuery(v string)`

SetQuery sets Query field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


