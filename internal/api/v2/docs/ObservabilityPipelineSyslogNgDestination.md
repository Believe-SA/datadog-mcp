# ObservabilityPipelineSyslogNgDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Keepalive** | Pointer to **int64** | Optional socket keepalive duration in milliseconds. | [optional] 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineSyslogNgDestinationType**](ObservabilityPipelineSyslogNgDestinationType.md) |  | [default to SYSLOG_NG]

## Methods

### NewObservabilityPipelineSyslogNgDestination

`func NewObservabilityPipelineSyslogNgDestination(id string, inputs []string, type_ ObservabilityPipelineSyslogNgDestinationType, ) *ObservabilityPipelineSyslogNgDestination`

NewObservabilityPipelineSyslogNgDestination instantiates a new ObservabilityPipelineSyslogNgDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSyslogNgDestinationWithDefaults

`func NewObservabilityPipelineSyslogNgDestinationWithDefaults() *ObservabilityPipelineSyslogNgDestination`

NewObservabilityPipelineSyslogNgDestinationWithDefaults instantiates a new ObservabilityPipelineSyslogNgDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineSyslogNgDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSyslogNgDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSyslogNgDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineSyslogNgDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineSyslogNgDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineSyslogNgDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetKeepalive

`func (o *ObservabilityPipelineSyslogNgDestination) GetKeepalive() int64`

GetKeepalive returns the Keepalive field if non-nil, zero value otherwise.

### GetKeepaliveOk

`func (o *ObservabilityPipelineSyslogNgDestination) GetKeepaliveOk() (*int64, bool)`

GetKeepaliveOk returns a tuple with the Keepalive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepalive

`func (o *ObservabilityPipelineSyslogNgDestination) SetKeepalive(v int64)`

SetKeepalive sets Keepalive field to given value.

### HasKeepalive

`func (o *ObservabilityPipelineSyslogNgDestination) HasKeepalive() bool`

HasKeepalive returns a boolean if a field has been set.

### GetTls

`func (o *ObservabilityPipelineSyslogNgDestination) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineSyslogNgDestination) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineSyslogNgDestination) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineSyslogNgDestination) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineSyslogNgDestination) GetType() ObservabilityPipelineSyslogNgDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSyslogNgDestination) GetTypeOk() (*ObservabilityPipelineSyslogNgDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSyslogNgDestination) SetType(v ObservabilityPipelineSyslogNgDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


