# ObservabilityPipelineRsyslogSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Mode** | [**ObservabilityPipelineSyslogSourceMode**](ObservabilityPipelineSyslogSourceMode.md) |  | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineRsyslogSourceType**](ObservabilityPipelineRsyslogSourceType.md) |  | [default to RSYSLOG]

## Methods

### NewObservabilityPipelineRsyslogSource

`func NewObservabilityPipelineRsyslogSource(id string, mode ObservabilityPipelineSyslogSourceMode, type_ ObservabilityPipelineRsyslogSourceType, ) *ObservabilityPipelineRsyslogSource`

NewObservabilityPipelineRsyslogSource instantiates a new ObservabilityPipelineRsyslogSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineRsyslogSourceWithDefaults

`func NewObservabilityPipelineRsyslogSourceWithDefaults() *ObservabilityPipelineRsyslogSource`

NewObservabilityPipelineRsyslogSourceWithDefaults instantiates a new ObservabilityPipelineRsyslogSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineRsyslogSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineRsyslogSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineRsyslogSource) SetId(v string)`

SetId sets Id field to given value.


### GetMode

`func (o *ObservabilityPipelineRsyslogSource) GetMode() ObservabilityPipelineSyslogSourceMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineRsyslogSource) GetModeOk() (*ObservabilityPipelineSyslogSourceMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineRsyslogSource) SetMode(v ObservabilityPipelineSyslogSourceMode)`

SetMode sets Mode field to given value.


### GetTls

`func (o *ObservabilityPipelineRsyslogSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineRsyslogSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineRsyslogSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineRsyslogSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineRsyslogSource) GetType() ObservabilityPipelineRsyslogSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineRsyslogSource) GetTypeOk() (*ObservabilityPipelineRsyslogSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineRsyslogSource) SetType(v ObservabilityPipelineRsyslogSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


