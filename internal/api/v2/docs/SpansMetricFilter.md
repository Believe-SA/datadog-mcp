# SpansMetricFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | Pointer to **string** | The search query - following the span search syntax. | [optional] [default to "*"]

## Methods

### NewSpansMetricFilter

`func NewSpansMetricFilter() *SpansMetricFilter`

NewSpansMetricFilter instantiates a new SpansMetricFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricFilterWithDefaults

`func NewSpansMetricFilterWithDefaults() *SpansMetricFilter`

NewSpansMetricFilterWithDefaults instantiates a new SpansMetricFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *SpansMetricFilter) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SpansMetricFilter) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SpansMetricFilter) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *SpansMetricFilter) HasQuery() bool`

HasQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


