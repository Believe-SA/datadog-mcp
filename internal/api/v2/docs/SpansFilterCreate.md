# SpansFilterCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | **string** | The search query - following the [span search syntax](https://docs.datadoghq.com/tracing/trace_explorer/query_syntax/). | 

## Methods

### NewSpansFilterCreate

`func NewSpansFilterCreate(query string, ) *SpansFilterCreate`

NewSpansFilterCreate instantiates a new SpansFilterCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansFilterCreateWithDefaults

`func NewSpansFilterCreateWithDefaults() *SpansFilterCreate`

NewSpansFilterCreateWithDefaults instantiates a new SpansFilterCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *SpansFilterCreate) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SpansFilterCreate) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SpansFilterCreate) SetQuery(v string)`

SetQuery sets Query field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


