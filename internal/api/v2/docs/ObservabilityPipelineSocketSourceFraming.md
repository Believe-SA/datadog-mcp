# ObservabilityPipelineSocketSourceFraming

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Method** | [**ObservabilityPipelineSocketSourceFramingChunkedGelfMethod**](ObservabilityPipelineSocketSourceFramingChunkedGelfMethod.md) |  | 
**Delimiter** | **string** | A single ASCII character used to delimit events. | 

## Methods

### NewObservabilityPipelineSocketSourceFraming

`func NewObservabilityPipelineSocketSourceFraming(method ObservabilityPipelineSocketSourceFramingChunkedGelfMethod, delimiter string, ) *ObservabilityPipelineSocketSourceFraming`

NewObservabilityPipelineSocketSourceFraming instantiates a new ObservabilityPipelineSocketSourceFraming object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSocketSourceFramingWithDefaults

`func NewObservabilityPipelineSocketSourceFramingWithDefaults() *ObservabilityPipelineSocketSourceFraming`

NewObservabilityPipelineSocketSourceFramingWithDefaults instantiates a new ObservabilityPipelineSocketSourceFraming object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMethod

`func (o *ObservabilityPipelineSocketSourceFraming) GetMethod() ObservabilityPipelineSocketSourceFramingChunkedGelfMethod`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *ObservabilityPipelineSocketSourceFraming) GetMethodOk() (*ObservabilityPipelineSocketSourceFramingChunkedGelfMethod, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *ObservabilityPipelineSocketSourceFraming) SetMethod(v ObservabilityPipelineSocketSourceFramingChunkedGelfMethod)`

SetMethod sets Method field to given value.


### GetDelimiter

`func (o *ObservabilityPipelineSocketSourceFraming) GetDelimiter() string`

GetDelimiter returns the Delimiter field if non-nil, zero value otherwise.

### GetDelimiterOk

`func (o *ObservabilityPipelineSocketSourceFraming) GetDelimiterOk() (*string, bool)`

GetDelimiterOk returns a tuple with the Delimiter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelimiter

`func (o *ObservabilityPipelineSocketSourceFraming) SetDelimiter(v string)`

SetDelimiter sets Delimiter field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


