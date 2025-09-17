# ObservabilityPipelineData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ObservabilityPipelineDataAttributes**](ObservabilityPipelineDataAttributes.md) |  | 
**Id** | **string** | Unique identifier for the pipeline. | 
**Type** | **string** | The resource type identifier. For pipeline resources, this should always be set to &#x60;pipelines&#x60;. | [default to "pipelines"]

## Methods

### NewObservabilityPipelineData

`func NewObservabilityPipelineData(attributes ObservabilityPipelineDataAttributes, id string, type_ string, ) *ObservabilityPipelineData`

NewObservabilityPipelineData instantiates a new ObservabilityPipelineData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineDataWithDefaults

`func NewObservabilityPipelineDataWithDefaults() *ObservabilityPipelineData`

NewObservabilityPipelineDataWithDefaults instantiates a new ObservabilityPipelineData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ObservabilityPipelineData) GetAttributes() ObservabilityPipelineDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ObservabilityPipelineData) GetAttributesOk() (*ObservabilityPipelineDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ObservabilityPipelineData) SetAttributes(v ObservabilityPipelineDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *ObservabilityPipelineData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ObservabilityPipelineData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineData) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


