# ObservabilityPipelineSumoLogicSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Type** | [**ObservabilityPipelineSumoLogicSourceType**](ObservabilityPipelineSumoLogicSourceType.md) |  | [default to SUMO_LOGIC]

## Methods

### NewObservabilityPipelineSumoLogicSource

`func NewObservabilityPipelineSumoLogicSource(id string, type_ ObservabilityPipelineSumoLogicSourceType, ) *ObservabilityPipelineSumoLogicSource`

NewObservabilityPipelineSumoLogicSource instantiates a new ObservabilityPipelineSumoLogicSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSumoLogicSourceWithDefaults

`func NewObservabilityPipelineSumoLogicSourceWithDefaults() *ObservabilityPipelineSumoLogicSource`

NewObservabilityPipelineSumoLogicSourceWithDefaults instantiates a new ObservabilityPipelineSumoLogicSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineSumoLogicSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSumoLogicSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSumoLogicSource) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ObservabilityPipelineSumoLogicSource) GetType() ObservabilityPipelineSumoLogicSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSumoLogicSource) GetTypeOk() (*ObservabilityPipelineSumoLogicSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSumoLogicSource) SetType(v ObservabilityPipelineSumoLogicSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


