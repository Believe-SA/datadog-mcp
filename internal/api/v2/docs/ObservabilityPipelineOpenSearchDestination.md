# ObservabilityPipelineOpenSearchDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BulkIndex** | Pointer to **string** | The index to write logs to. | [optional] 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineOpenSearchDestinationType**](ObservabilityPipelineOpenSearchDestinationType.md) |  | [default to OPENSEARCH]

## Methods

### NewObservabilityPipelineOpenSearchDestination

`func NewObservabilityPipelineOpenSearchDestination(id string, inputs []string, type_ ObservabilityPipelineOpenSearchDestinationType, ) *ObservabilityPipelineOpenSearchDestination`

NewObservabilityPipelineOpenSearchDestination instantiates a new ObservabilityPipelineOpenSearchDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineOpenSearchDestinationWithDefaults

`func NewObservabilityPipelineOpenSearchDestinationWithDefaults() *ObservabilityPipelineOpenSearchDestination`

NewObservabilityPipelineOpenSearchDestinationWithDefaults instantiates a new ObservabilityPipelineOpenSearchDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBulkIndex

`func (o *ObservabilityPipelineOpenSearchDestination) GetBulkIndex() string`

GetBulkIndex returns the BulkIndex field if non-nil, zero value otherwise.

### GetBulkIndexOk

`func (o *ObservabilityPipelineOpenSearchDestination) GetBulkIndexOk() (*string, bool)`

GetBulkIndexOk returns a tuple with the BulkIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBulkIndex

`func (o *ObservabilityPipelineOpenSearchDestination) SetBulkIndex(v string)`

SetBulkIndex sets BulkIndex field to given value.

### HasBulkIndex

`func (o *ObservabilityPipelineOpenSearchDestination) HasBulkIndex() bool`

HasBulkIndex returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineOpenSearchDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineOpenSearchDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineOpenSearchDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineOpenSearchDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineOpenSearchDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineOpenSearchDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineOpenSearchDestination) GetType() ObservabilityPipelineOpenSearchDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineOpenSearchDestination) GetTypeOk() (*ObservabilityPipelineOpenSearchDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineOpenSearchDestination) SetType(v ObservabilityPipelineOpenSearchDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


