# ObservabilityPipelineElasticsearchDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiVersion** | Pointer to [**ObservabilityPipelineElasticsearchDestinationApiVersion**](ObservabilityPipelineElasticsearchDestinationApiVersion.md) |  | [optional] 
**BulkIndex** | Pointer to **string** | The index to write logs to in Elasticsearch. | [optional] 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineElasticsearchDestinationType**](ObservabilityPipelineElasticsearchDestinationType.md) |  | [default to ELASTICSEARCH]

## Methods

### NewObservabilityPipelineElasticsearchDestination

`func NewObservabilityPipelineElasticsearchDestination(id string, inputs []string, type_ ObservabilityPipelineElasticsearchDestinationType, ) *ObservabilityPipelineElasticsearchDestination`

NewObservabilityPipelineElasticsearchDestination instantiates a new ObservabilityPipelineElasticsearchDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineElasticsearchDestinationWithDefaults

`func NewObservabilityPipelineElasticsearchDestinationWithDefaults() *ObservabilityPipelineElasticsearchDestination`

NewObservabilityPipelineElasticsearchDestinationWithDefaults instantiates a new ObservabilityPipelineElasticsearchDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiVersion

`func (o *ObservabilityPipelineElasticsearchDestination) GetApiVersion() ObservabilityPipelineElasticsearchDestinationApiVersion`

GetApiVersion returns the ApiVersion field if non-nil, zero value otherwise.

### GetApiVersionOk

`func (o *ObservabilityPipelineElasticsearchDestination) GetApiVersionOk() (*ObservabilityPipelineElasticsearchDestinationApiVersion, bool)`

GetApiVersionOk returns a tuple with the ApiVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiVersion

`func (o *ObservabilityPipelineElasticsearchDestination) SetApiVersion(v ObservabilityPipelineElasticsearchDestinationApiVersion)`

SetApiVersion sets ApiVersion field to given value.

### HasApiVersion

`func (o *ObservabilityPipelineElasticsearchDestination) HasApiVersion() bool`

HasApiVersion returns a boolean if a field has been set.

### GetBulkIndex

`func (o *ObservabilityPipelineElasticsearchDestination) GetBulkIndex() string`

GetBulkIndex returns the BulkIndex field if non-nil, zero value otherwise.

### GetBulkIndexOk

`func (o *ObservabilityPipelineElasticsearchDestination) GetBulkIndexOk() (*string, bool)`

GetBulkIndexOk returns a tuple with the BulkIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBulkIndex

`func (o *ObservabilityPipelineElasticsearchDestination) SetBulkIndex(v string)`

SetBulkIndex sets BulkIndex field to given value.

### HasBulkIndex

`func (o *ObservabilityPipelineElasticsearchDestination) HasBulkIndex() bool`

HasBulkIndex returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineElasticsearchDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineElasticsearchDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineElasticsearchDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineElasticsearchDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineElasticsearchDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineElasticsearchDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineElasticsearchDestination) GetType() ObservabilityPipelineElasticsearchDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineElasticsearchDestination) GetTypeOk() (*ObservabilityPipelineElasticsearchDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineElasticsearchDestination) SetType(v ObservabilityPipelineElasticsearchDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


