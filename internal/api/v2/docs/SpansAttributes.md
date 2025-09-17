# SpansAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to **map[string]interface{}** | JSON object of attributes from your span. | [optional] 
**Custom** | Pointer to **map[string]interface{}** | JSON object of custom spans data. | [optional] 
**EndTimestamp** | Pointer to **time.Time** | End timestamp of your span. | [optional] 
**Env** | Pointer to **string** | Name of the environment from where the spans are being sent. | [optional] 
**Host** | Pointer to **string** | Name of the machine from where the spans are being sent. | [optional] 
**IngestionReason** | Pointer to **string** | The reason why the span was ingested. | [optional] 
**ParentId** | Pointer to **string** | Id of the span that&#39;s parent of this span. | [optional] 
**ResourceHash** | Pointer to **string** | Unique identifier of the resource. | [optional] 
**ResourceName** | Pointer to **string** | The name of the resource. | [optional] 
**RetainedBy** | Pointer to **string** | The reason why the span was indexed. | [optional] 
**Service** | Pointer to **string** | The name of the application or service generating the span events. It is used to switch from APM to Logs, so make sure you define the same value when you use both products. | [optional] 
**SingleSpan** | Pointer to **bool** | Whether or not the span was collected as a stand-alone span. Always associated to \&quot;single_span\&quot; ingestion_reason if true. | [optional] 
**SpanId** | Pointer to **string** | Id of the span. | [optional] 
**StartTimestamp** | Pointer to **time.Time** | Start timestamp of your span. | [optional] 
**Tags** | Pointer to **[]string** | Array of tags associated with your span. | [optional] 
**TraceId** | Pointer to **string** | Id of the trace to which the span belongs. | [optional] 
**Type** | Pointer to **string** | The type of the span. | [optional] 

## Methods

### NewSpansAttributes

`func NewSpansAttributes() *SpansAttributes`

NewSpansAttributes instantiates a new SpansAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansAttributesWithDefaults

`func NewSpansAttributesWithDefaults() *SpansAttributes`

NewSpansAttributesWithDefaults instantiates a new SpansAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SpansAttributes) GetAttributes() map[string]interface{}`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SpansAttributes) GetAttributesOk() (*map[string]interface{}, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SpansAttributes) SetAttributes(v map[string]interface{})`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SpansAttributes) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetCustom

`func (o *SpansAttributes) GetCustom() map[string]interface{}`

GetCustom returns the Custom field if non-nil, zero value otherwise.

### GetCustomOk

`func (o *SpansAttributes) GetCustomOk() (*map[string]interface{}, bool)`

GetCustomOk returns a tuple with the Custom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustom

`func (o *SpansAttributes) SetCustom(v map[string]interface{})`

SetCustom sets Custom field to given value.

### HasCustom

`func (o *SpansAttributes) HasCustom() bool`

HasCustom returns a boolean if a field has been set.

### GetEndTimestamp

`func (o *SpansAttributes) GetEndTimestamp() time.Time`

GetEndTimestamp returns the EndTimestamp field if non-nil, zero value otherwise.

### GetEndTimestampOk

`func (o *SpansAttributes) GetEndTimestampOk() (*time.Time, bool)`

GetEndTimestampOk returns a tuple with the EndTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTimestamp

`func (o *SpansAttributes) SetEndTimestamp(v time.Time)`

SetEndTimestamp sets EndTimestamp field to given value.

### HasEndTimestamp

`func (o *SpansAttributes) HasEndTimestamp() bool`

HasEndTimestamp returns a boolean if a field has been set.

### GetEnv

`func (o *SpansAttributes) GetEnv() string`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *SpansAttributes) GetEnvOk() (*string, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *SpansAttributes) SetEnv(v string)`

SetEnv sets Env field to given value.

### HasEnv

`func (o *SpansAttributes) HasEnv() bool`

HasEnv returns a boolean if a field has been set.

### GetHost

`func (o *SpansAttributes) GetHost() string`

GetHost returns the Host field if non-nil, zero value otherwise.

### GetHostOk

`func (o *SpansAttributes) GetHostOk() (*string, bool)`

GetHostOk returns a tuple with the Host field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHost

`func (o *SpansAttributes) SetHost(v string)`

SetHost sets Host field to given value.

### HasHost

`func (o *SpansAttributes) HasHost() bool`

HasHost returns a boolean if a field has been set.

### GetIngestionReason

`func (o *SpansAttributes) GetIngestionReason() string`

GetIngestionReason returns the IngestionReason field if non-nil, zero value otherwise.

### GetIngestionReasonOk

`func (o *SpansAttributes) GetIngestionReasonOk() (*string, bool)`

GetIngestionReasonOk returns a tuple with the IngestionReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngestionReason

`func (o *SpansAttributes) SetIngestionReason(v string)`

SetIngestionReason sets IngestionReason field to given value.

### HasIngestionReason

`func (o *SpansAttributes) HasIngestionReason() bool`

HasIngestionReason returns a boolean if a field has been set.

### GetParentId

`func (o *SpansAttributes) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *SpansAttributes) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *SpansAttributes) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *SpansAttributes) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### GetResourceHash

`func (o *SpansAttributes) GetResourceHash() string`

GetResourceHash returns the ResourceHash field if non-nil, zero value otherwise.

### GetResourceHashOk

`func (o *SpansAttributes) GetResourceHashOk() (*string, bool)`

GetResourceHashOk returns a tuple with the ResourceHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceHash

`func (o *SpansAttributes) SetResourceHash(v string)`

SetResourceHash sets ResourceHash field to given value.

### HasResourceHash

`func (o *SpansAttributes) HasResourceHash() bool`

HasResourceHash returns a boolean if a field has been set.

### GetResourceName

`func (o *SpansAttributes) GetResourceName() string`

GetResourceName returns the ResourceName field if non-nil, zero value otherwise.

### GetResourceNameOk

`func (o *SpansAttributes) GetResourceNameOk() (*string, bool)`

GetResourceNameOk returns a tuple with the ResourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceName

`func (o *SpansAttributes) SetResourceName(v string)`

SetResourceName sets ResourceName field to given value.

### HasResourceName

`func (o *SpansAttributes) HasResourceName() bool`

HasResourceName returns a boolean if a field has been set.

### GetRetainedBy

`func (o *SpansAttributes) GetRetainedBy() string`

GetRetainedBy returns the RetainedBy field if non-nil, zero value otherwise.

### GetRetainedByOk

`func (o *SpansAttributes) GetRetainedByOk() (*string, bool)`

GetRetainedByOk returns a tuple with the RetainedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetainedBy

`func (o *SpansAttributes) SetRetainedBy(v string)`

SetRetainedBy sets RetainedBy field to given value.

### HasRetainedBy

`func (o *SpansAttributes) HasRetainedBy() bool`

HasRetainedBy returns a boolean if a field has been set.

### GetService

`func (o *SpansAttributes) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *SpansAttributes) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *SpansAttributes) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *SpansAttributes) HasService() bool`

HasService returns a boolean if a field has been set.

### GetSingleSpan

`func (o *SpansAttributes) GetSingleSpan() bool`

GetSingleSpan returns the SingleSpan field if non-nil, zero value otherwise.

### GetSingleSpanOk

`func (o *SpansAttributes) GetSingleSpanOk() (*bool, bool)`

GetSingleSpanOk returns a tuple with the SingleSpan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSingleSpan

`func (o *SpansAttributes) SetSingleSpan(v bool)`

SetSingleSpan sets SingleSpan field to given value.

### HasSingleSpan

`func (o *SpansAttributes) HasSingleSpan() bool`

HasSingleSpan returns a boolean if a field has been set.

### GetSpanId

`func (o *SpansAttributes) GetSpanId() string`

GetSpanId returns the SpanId field if non-nil, zero value otherwise.

### GetSpanIdOk

`func (o *SpansAttributes) GetSpanIdOk() (*string, bool)`

GetSpanIdOk returns a tuple with the SpanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanId

`func (o *SpansAttributes) SetSpanId(v string)`

SetSpanId sets SpanId field to given value.

### HasSpanId

`func (o *SpansAttributes) HasSpanId() bool`

HasSpanId returns a boolean if a field has been set.

### GetStartTimestamp

`func (o *SpansAttributes) GetStartTimestamp() time.Time`

GetStartTimestamp returns the StartTimestamp field if non-nil, zero value otherwise.

### GetStartTimestampOk

`func (o *SpansAttributes) GetStartTimestampOk() (*time.Time, bool)`

GetStartTimestampOk returns a tuple with the StartTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimestamp

`func (o *SpansAttributes) SetStartTimestamp(v time.Time)`

SetStartTimestamp sets StartTimestamp field to given value.

### HasStartTimestamp

`func (o *SpansAttributes) HasStartTimestamp() bool`

HasStartTimestamp returns a boolean if a field has been set.

### GetTags

`func (o *SpansAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SpansAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SpansAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SpansAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTraceId

`func (o *SpansAttributes) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *SpansAttributes) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *SpansAttributes) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.

### HasTraceId

`func (o *SpansAttributes) HasTraceId() bool`

HasTraceId returns a boolean if a field has been set.

### GetType

`func (o *SpansAttributes) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SpansAttributes) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SpansAttributes) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *SpansAttributes) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


