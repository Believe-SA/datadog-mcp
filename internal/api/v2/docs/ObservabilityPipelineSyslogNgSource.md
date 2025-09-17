# ObservabilityPipelineSyslogNgSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Mode** | [**ObservabilityPipelineSyslogSourceMode**](ObservabilityPipelineSyslogSourceMode.md) |  | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineSyslogNgSourceType**](ObservabilityPipelineSyslogNgSourceType.md) |  | [default to SYSLOG_NG]

## Methods

### NewObservabilityPipelineSyslogNgSource

`func NewObservabilityPipelineSyslogNgSource(id string, mode ObservabilityPipelineSyslogSourceMode, type_ ObservabilityPipelineSyslogNgSourceType, ) *ObservabilityPipelineSyslogNgSource`

NewObservabilityPipelineSyslogNgSource instantiates a new ObservabilityPipelineSyslogNgSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSyslogNgSourceWithDefaults

`func NewObservabilityPipelineSyslogNgSourceWithDefaults() *ObservabilityPipelineSyslogNgSource`

NewObservabilityPipelineSyslogNgSourceWithDefaults instantiates a new ObservabilityPipelineSyslogNgSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineSyslogNgSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSyslogNgSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSyslogNgSource) SetId(v string)`

SetId sets Id field to given value.


### GetMode

`func (o *ObservabilityPipelineSyslogNgSource) GetMode() ObservabilityPipelineSyslogSourceMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineSyslogNgSource) GetModeOk() (*ObservabilityPipelineSyslogSourceMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineSyslogNgSource) SetMode(v ObservabilityPipelineSyslogSourceMode)`

SetMode sets Mode field to given value.


### GetTls

`func (o *ObservabilityPipelineSyslogNgSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineSyslogNgSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineSyslogNgSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineSyslogNgSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineSyslogNgSource) GetType() ObservabilityPipelineSyslogNgSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSyslogNgSource) GetTypeOk() (*ObservabilityPipelineSyslogNgSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSyslogNgSource) SetType(v ObservabilityPipelineSyslogNgSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


