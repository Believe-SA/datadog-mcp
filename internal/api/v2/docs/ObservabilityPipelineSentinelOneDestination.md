# ObservabilityPipelineSentinelOneDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Region** | [**ObservabilityPipelineSentinelOneDestinationRegion**](ObservabilityPipelineSentinelOneDestinationRegion.md) |  | 
**Type** | [**ObservabilityPipelineSentinelOneDestinationType**](ObservabilityPipelineSentinelOneDestinationType.md) |  | [default to SENTINEL_ONE]

## Methods

### NewObservabilityPipelineSentinelOneDestination

`func NewObservabilityPipelineSentinelOneDestination(id string, inputs []string, region ObservabilityPipelineSentinelOneDestinationRegion, type_ ObservabilityPipelineSentinelOneDestinationType, ) *ObservabilityPipelineSentinelOneDestination`

NewObservabilityPipelineSentinelOneDestination instantiates a new ObservabilityPipelineSentinelOneDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSentinelOneDestinationWithDefaults

`func NewObservabilityPipelineSentinelOneDestinationWithDefaults() *ObservabilityPipelineSentinelOneDestination`

NewObservabilityPipelineSentinelOneDestinationWithDefaults instantiates a new ObservabilityPipelineSentinelOneDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineSentinelOneDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSentinelOneDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSentinelOneDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineSentinelOneDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineSentinelOneDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineSentinelOneDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetRegion

`func (o *ObservabilityPipelineSentinelOneDestination) GetRegion() ObservabilityPipelineSentinelOneDestinationRegion`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ObservabilityPipelineSentinelOneDestination) GetRegionOk() (*ObservabilityPipelineSentinelOneDestinationRegion, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ObservabilityPipelineSentinelOneDestination) SetRegion(v ObservabilityPipelineSentinelOneDestinationRegion)`

SetRegion sets Region field to given value.


### GetType

`func (o *ObservabilityPipelineSentinelOneDestination) GetType() ObservabilityPipelineSentinelOneDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSentinelOneDestination) GetTypeOk() (*ObservabilityPipelineSentinelOneDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSentinelOneDestination) SetType(v ObservabilityPipelineSentinelOneDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


