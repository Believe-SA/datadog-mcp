# SoftwareCatalogTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SoftwareCatalogTrigger** | **map[string]interface{}** | Trigger a workflow from Software Catalog. | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewSoftwareCatalogTriggerWrapper

`func NewSoftwareCatalogTriggerWrapper(softwareCatalogTrigger map[string]interface{}, ) *SoftwareCatalogTriggerWrapper`

NewSoftwareCatalogTriggerWrapper instantiates a new SoftwareCatalogTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSoftwareCatalogTriggerWrapperWithDefaults

`func NewSoftwareCatalogTriggerWrapperWithDefaults() *SoftwareCatalogTriggerWrapper`

NewSoftwareCatalogTriggerWrapperWithDefaults instantiates a new SoftwareCatalogTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSoftwareCatalogTrigger

`func (o *SoftwareCatalogTriggerWrapper) GetSoftwareCatalogTrigger() map[string]interface{}`

GetSoftwareCatalogTrigger returns the SoftwareCatalogTrigger field if non-nil, zero value otherwise.

### GetSoftwareCatalogTriggerOk

`func (o *SoftwareCatalogTriggerWrapper) GetSoftwareCatalogTriggerOk() (*map[string]interface{}, bool)`

GetSoftwareCatalogTriggerOk returns a tuple with the SoftwareCatalogTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareCatalogTrigger

`func (o *SoftwareCatalogTriggerWrapper) SetSoftwareCatalogTrigger(v map[string]interface{})`

SetSoftwareCatalogTrigger sets SoftwareCatalogTrigger field to given value.


### GetStartStepNames

`func (o *SoftwareCatalogTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *SoftwareCatalogTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *SoftwareCatalogTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *SoftwareCatalogTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


