# ObservabilityPipelineSplunkTcpSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineSplunkTcpSourceType**](ObservabilityPipelineSplunkTcpSourceType.md) |  | [default to SPLUNK_TCP]

## Methods

### NewObservabilityPipelineSplunkTcpSource

`func NewObservabilityPipelineSplunkTcpSource(id string, type_ ObservabilityPipelineSplunkTcpSourceType, ) *ObservabilityPipelineSplunkTcpSource`

NewObservabilityPipelineSplunkTcpSource instantiates a new ObservabilityPipelineSplunkTcpSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSplunkTcpSourceWithDefaults

`func NewObservabilityPipelineSplunkTcpSourceWithDefaults() *ObservabilityPipelineSplunkTcpSource`

NewObservabilityPipelineSplunkTcpSourceWithDefaults instantiates a new ObservabilityPipelineSplunkTcpSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineSplunkTcpSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSplunkTcpSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSplunkTcpSource) SetId(v string)`

SetId sets Id field to given value.


### GetTls

`func (o *ObservabilityPipelineSplunkTcpSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineSplunkTcpSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineSplunkTcpSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineSplunkTcpSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineSplunkTcpSource) GetType() ObservabilityPipelineSplunkTcpSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSplunkTcpSource) GetTypeOk() (*ObservabilityPipelineSplunkTcpSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSplunkTcpSource) SetType(v ObservabilityPipelineSplunkTcpSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


