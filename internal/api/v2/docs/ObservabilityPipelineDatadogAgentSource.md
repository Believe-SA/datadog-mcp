# ObservabilityPipelineDatadogAgentSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineDatadogAgentSourceType**](ObservabilityPipelineDatadogAgentSourceType.md) |  | [default to DATADOG_AGENT]

## Methods

### NewObservabilityPipelineDatadogAgentSource

`func NewObservabilityPipelineDatadogAgentSource(id string, type_ ObservabilityPipelineDatadogAgentSourceType, ) *ObservabilityPipelineDatadogAgentSource`

NewObservabilityPipelineDatadogAgentSource instantiates a new ObservabilityPipelineDatadogAgentSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineDatadogAgentSourceWithDefaults

`func NewObservabilityPipelineDatadogAgentSourceWithDefaults() *ObservabilityPipelineDatadogAgentSource`

NewObservabilityPipelineDatadogAgentSourceWithDefaults instantiates a new ObservabilityPipelineDatadogAgentSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineDatadogAgentSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineDatadogAgentSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineDatadogAgentSource) SetId(v string)`

SetId sets Id field to given value.


### GetTls

`func (o *ObservabilityPipelineDatadogAgentSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineDatadogAgentSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineDatadogAgentSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineDatadogAgentSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineDatadogAgentSource) GetType() ObservabilityPipelineDatadogAgentSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineDatadogAgentSource) GetTypeOk() (*ObservabilityPipelineDatadogAgentSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineDatadogAgentSource) SetType(v ObservabilityPipelineDatadogAgentSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


