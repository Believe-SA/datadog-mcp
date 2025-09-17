# ObservabilityPipelineFluentBitSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (for example, as the &#x60;input&#x60; to downstream components). | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineFluentBitSourceType**](ObservabilityPipelineFluentBitSourceType.md) |  | [default to FLUENT_BIT]

## Methods

### NewObservabilityPipelineFluentBitSource

`func NewObservabilityPipelineFluentBitSource(id string, type_ ObservabilityPipelineFluentBitSourceType, ) *ObservabilityPipelineFluentBitSource`

NewObservabilityPipelineFluentBitSource instantiates a new ObservabilityPipelineFluentBitSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineFluentBitSourceWithDefaults

`func NewObservabilityPipelineFluentBitSourceWithDefaults() *ObservabilityPipelineFluentBitSource`

NewObservabilityPipelineFluentBitSourceWithDefaults instantiates a new ObservabilityPipelineFluentBitSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineFluentBitSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineFluentBitSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineFluentBitSource) SetId(v string)`

SetId sets Id field to given value.


### GetTls

`func (o *ObservabilityPipelineFluentBitSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineFluentBitSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineFluentBitSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineFluentBitSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineFluentBitSource) GetType() ObservabilityPipelineFluentBitSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineFluentBitSource) GetTypeOk() (*ObservabilityPipelineFluentBitSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineFluentBitSource) SetType(v ObservabilityPipelineFluentBitSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


