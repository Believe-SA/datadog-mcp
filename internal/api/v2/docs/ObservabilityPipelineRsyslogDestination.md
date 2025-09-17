# ObservabilityPipelineRsyslogDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Keepalive** | Pointer to **int64** | Optional socket keepalive duration in milliseconds. | [optional] 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineRsyslogDestinationType**](ObservabilityPipelineRsyslogDestinationType.md) |  | [default to RSYSLOG]

## Methods

### NewObservabilityPipelineRsyslogDestination

`func NewObservabilityPipelineRsyslogDestination(id string, inputs []string, type_ ObservabilityPipelineRsyslogDestinationType, ) *ObservabilityPipelineRsyslogDestination`

NewObservabilityPipelineRsyslogDestination instantiates a new ObservabilityPipelineRsyslogDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineRsyslogDestinationWithDefaults

`func NewObservabilityPipelineRsyslogDestinationWithDefaults() *ObservabilityPipelineRsyslogDestination`

NewObservabilityPipelineRsyslogDestinationWithDefaults instantiates a new ObservabilityPipelineRsyslogDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineRsyslogDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineRsyslogDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineRsyslogDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineRsyslogDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineRsyslogDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineRsyslogDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetKeepalive

`func (o *ObservabilityPipelineRsyslogDestination) GetKeepalive() int64`

GetKeepalive returns the Keepalive field if non-nil, zero value otherwise.

### GetKeepaliveOk

`func (o *ObservabilityPipelineRsyslogDestination) GetKeepaliveOk() (*int64, bool)`

GetKeepaliveOk returns a tuple with the Keepalive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepalive

`func (o *ObservabilityPipelineRsyslogDestination) SetKeepalive(v int64)`

SetKeepalive sets Keepalive field to given value.

### HasKeepalive

`func (o *ObservabilityPipelineRsyslogDestination) HasKeepalive() bool`

HasKeepalive returns a boolean if a field has been set.

### GetTls

`func (o *ObservabilityPipelineRsyslogDestination) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineRsyslogDestination) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineRsyslogDestination) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineRsyslogDestination) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineRsyslogDestination) GetType() ObservabilityPipelineRsyslogDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineRsyslogDestination) GetTypeOk() (*ObservabilityPipelineRsyslogDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineRsyslogDestination) SetType(v ObservabilityPipelineRsyslogDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


