# ObservabilityPipelineFluentdSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (for example, as the &#x60;input&#x60; to downstream components). | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineFluentdSourceType**](ObservabilityPipelineFluentdSourceType.md) |  | [default to FLUENTD]

## Methods

### NewObservabilityPipelineFluentdSource

`func NewObservabilityPipelineFluentdSource(id string, type_ ObservabilityPipelineFluentdSourceType, ) *ObservabilityPipelineFluentdSource`

NewObservabilityPipelineFluentdSource instantiates a new ObservabilityPipelineFluentdSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineFluentdSourceWithDefaults

`func NewObservabilityPipelineFluentdSourceWithDefaults() *ObservabilityPipelineFluentdSource`

NewObservabilityPipelineFluentdSourceWithDefaults instantiates a new ObservabilityPipelineFluentdSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineFluentdSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineFluentdSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineFluentdSource) SetId(v string)`

SetId sets Id field to given value.


### GetTls

`func (o *ObservabilityPipelineFluentdSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineFluentdSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineFluentdSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineFluentdSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineFluentdSource) GetType() ObservabilityPipelineFluentdSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineFluentdSource) GetTypeOk() (*ObservabilityPipelineFluentdSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineFluentdSource) SetType(v ObservabilityPipelineFluentdSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


