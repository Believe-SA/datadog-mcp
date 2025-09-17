# SpansAggregateResponseMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Elapsed** | Pointer to **int64** | The time elapsed in milliseconds. | [optional] 
**RequestId** | Pointer to **string** | The identifier of the request. | [optional] 
**Status** | Pointer to [**SpansAggregateResponseStatus**](SpansAggregateResponseStatus.md) |  | [optional] 
**Warnings** | Pointer to [**[]SpansWarning**](SpansWarning.md) | A list of warnings (non fatal errors) encountered, partial results might be returned if warnings are present in the response. | [optional] 

## Methods

### NewSpansAggregateResponseMetadata

`func NewSpansAggregateResponseMetadata() *SpansAggregateResponseMetadata`

NewSpansAggregateResponseMetadata instantiates a new SpansAggregateResponseMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansAggregateResponseMetadataWithDefaults

`func NewSpansAggregateResponseMetadataWithDefaults() *SpansAggregateResponseMetadata`

NewSpansAggregateResponseMetadataWithDefaults instantiates a new SpansAggregateResponseMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetElapsed

`func (o *SpansAggregateResponseMetadata) GetElapsed() int64`

GetElapsed returns the Elapsed field if non-nil, zero value otherwise.

### GetElapsedOk

`func (o *SpansAggregateResponseMetadata) GetElapsedOk() (*int64, bool)`

GetElapsedOk returns a tuple with the Elapsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElapsed

`func (o *SpansAggregateResponseMetadata) SetElapsed(v int64)`

SetElapsed sets Elapsed field to given value.

### HasElapsed

`func (o *SpansAggregateResponseMetadata) HasElapsed() bool`

HasElapsed returns a boolean if a field has been set.

### GetRequestId

`func (o *SpansAggregateResponseMetadata) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *SpansAggregateResponseMetadata) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *SpansAggregateResponseMetadata) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *SpansAggregateResponseMetadata) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetStatus

`func (o *SpansAggregateResponseMetadata) GetStatus() SpansAggregateResponseStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SpansAggregateResponseMetadata) GetStatusOk() (*SpansAggregateResponseStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SpansAggregateResponseMetadata) SetStatus(v SpansAggregateResponseStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SpansAggregateResponseMetadata) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetWarnings

`func (o *SpansAggregateResponseMetadata) GetWarnings() []SpansWarning`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *SpansAggregateResponseMetadata) GetWarningsOk() (*[]SpansWarning, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *SpansAggregateResponseMetadata) SetWarnings(v []SpansWarning)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *SpansAggregateResponseMetadata) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


