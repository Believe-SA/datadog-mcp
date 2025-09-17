# ObservabilityPipelineNewRelicDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Region** | [**ObservabilityPipelineNewRelicDestinationRegion**](ObservabilityPipelineNewRelicDestinationRegion.md) |  | 
**Type** | [**ObservabilityPipelineNewRelicDestinationType**](ObservabilityPipelineNewRelicDestinationType.md) |  | [default to NEW_RELIC]

## Methods

### NewObservabilityPipelineNewRelicDestination

`func NewObservabilityPipelineNewRelicDestination(id string, inputs []string, region ObservabilityPipelineNewRelicDestinationRegion, type_ ObservabilityPipelineNewRelicDestinationType, ) *ObservabilityPipelineNewRelicDestination`

NewObservabilityPipelineNewRelicDestination instantiates a new ObservabilityPipelineNewRelicDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineNewRelicDestinationWithDefaults

`func NewObservabilityPipelineNewRelicDestinationWithDefaults() *ObservabilityPipelineNewRelicDestination`

NewObservabilityPipelineNewRelicDestinationWithDefaults instantiates a new ObservabilityPipelineNewRelicDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineNewRelicDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineNewRelicDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineNewRelicDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineNewRelicDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineNewRelicDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineNewRelicDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetRegion

`func (o *ObservabilityPipelineNewRelicDestination) GetRegion() ObservabilityPipelineNewRelicDestinationRegion`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ObservabilityPipelineNewRelicDestination) GetRegionOk() (*ObservabilityPipelineNewRelicDestinationRegion, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ObservabilityPipelineNewRelicDestination) SetRegion(v ObservabilityPipelineNewRelicDestinationRegion)`

SetRegion sets Region field to given value.


### GetType

`func (o *ObservabilityPipelineNewRelicDestination) GetType() ObservabilityPipelineNewRelicDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineNewRelicDestination) GetTypeOk() (*ObservabilityPipelineNewRelicDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineNewRelicDestination) SetType(v ObservabilityPipelineNewRelicDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


