# ObservabilityPipelineSplunkHecDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoExtractTimestamp** | Pointer to **bool** | If &#x60;true&#x60;, Splunk tries to extract timestamps from incoming log events. If &#x60;false&#x60;, Splunk assigns the time the event was received.  | [optional] 
**Encoding** | Pointer to [**ObservabilityPipelineSplunkHecDestinationEncoding**](ObservabilityPipelineSplunkHecDestinationEncoding.md) |  | [optional] 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Index** | Pointer to **string** | Optional name of the Splunk index where logs are written. | [optional] 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Sourcetype** | Pointer to **string** | The Splunk sourcetype to assign to log events. | [optional] 
**Type** | [**ObservabilityPipelineSplunkHecDestinationType**](ObservabilityPipelineSplunkHecDestinationType.md) |  | [default to SPLUNK_HEC]

## Methods

### NewObservabilityPipelineSplunkHecDestination

`func NewObservabilityPipelineSplunkHecDestination(id string, inputs []string, type_ ObservabilityPipelineSplunkHecDestinationType, ) *ObservabilityPipelineSplunkHecDestination`

NewObservabilityPipelineSplunkHecDestination instantiates a new ObservabilityPipelineSplunkHecDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSplunkHecDestinationWithDefaults

`func NewObservabilityPipelineSplunkHecDestinationWithDefaults() *ObservabilityPipelineSplunkHecDestination`

NewObservabilityPipelineSplunkHecDestinationWithDefaults instantiates a new ObservabilityPipelineSplunkHecDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoExtractTimestamp

`func (o *ObservabilityPipelineSplunkHecDestination) GetAutoExtractTimestamp() bool`

GetAutoExtractTimestamp returns the AutoExtractTimestamp field if non-nil, zero value otherwise.

### GetAutoExtractTimestampOk

`func (o *ObservabilityPipelineSplunkHecDestination) GetAutoExtractTimestampOk() (*bool, bool)`

GetAutoExtractTimestampOk returns a tuple with the AutoExtractTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoExtractTimestamp

`func (o *ObservabilityPipelineSplunkHecDestination) SetAutoExtractTimestamp(v bool)`

SetAutoExtractTimestamp sets AutoExtractTimestamp field to given value.

### HasAutoExtractTimestamp

`func (o *ObservabilityPipelineSplunkHecDestination) HasAutoExtractTimestamp() bool`

HasAutoExtractTimestamp returns a boolean if a field has been set.

### GetEncoding

`func (o *ObservabilityPipelineSplunkHecDestination) GetEncoding() ObservabilityPipelineSplunkHecDestinationEncoding`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *ObservabilityPipelineSplunkHecDestination) GetEncodingOk() (*ObservabilityPipelineSplunkHecDestinationEncoding, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *ObservabilityPipelineSplunkHecDestination) SetEncoding(v ObservabilityPipelineSplunkHecDestinationEncoding)`

SetEncoding sets Encoding field to given value.

### HasEncoding

`func (o *ObservabilityPipelineSplunkHecDestination) HasEncoding() bool`

HasEncoding returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineSplunkHecDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSplunkHecDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSplunkHecDestination) SetId(v string)`

SetId sets Id field to given value.


### GetIndex

`func (o *ObservabilityPipelineSplunkHecDestination) GetIndex() string`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *ObservabilityPipelineSplunkHecDestination) GetIndexOk() (*string, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *ObservabilityPipelineSplunkHecDestination) SetIndex(v string)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *ObservabilityPipelineSplunkHecDestination) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetInputs

`func (o *ObservabilityPipelineSplunkHecDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineSplunkHecDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineSplunkHecDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetSourcetype

`func (o *ObservabilityPipelineSplunkHecDestination) GetSourcetype() string`

GetSourcetype returns the Sourcetype field if non-nil, zero value otherwise.

### GetSourcetypeOk

`func (o *ObservabilityPipelineSplunkHecDestination) GetSourcetypeOk() (*string, bool)`

GetSourcetypeOk returns a tuple with the Sourcetype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcetype

`func (o *ObservabilityPipelineSplunkHecDestination) SetSourcetype(v string)`

SetSourcetype sets Sourcetype field to given value.

### HasSourcetype

`func (o *ObservabilityPipelineSplunkHecDestination) HasSourcetype() bool`

HasSourcetype returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineSplunkHecDestination) GetType() ObservabilityPipelineSplunkHecDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSplunkHecDestination) GetTypeOk() (*ObservabilityPipelineSplunkHecDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSplunkHecDestination) SetType(v ObservabilityPipelineSplunkHecDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


