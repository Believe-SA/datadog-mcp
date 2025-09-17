# ObservabilityPipelineRenameFieldsProcessorField

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Destination** | **string** | The field name to assign the renamed value to. | 
**PreserveSource** | **bool** | Indicates whether the original field, that is received from the source, should be kept (&#x60;true&#x60;) or removed (&#x60;false&#x60;) after renaming. | 
**Source** | **string** | The original field name in the log event that should be renamed. | 

## Methods

### NewObservabilityPipelineRenameFieldsProcessorField

`func NewObservabilityPipelineRenameFieldsProcessorField(destination string, preserveSource bool, source string, ) *ObservabilityPipelineRenameFieldsProcessorField`

NewObservabilityPipelineRenameFieldsProcessorField instantiates a new ObservabilityPipelineRenameFieldsProcessorField object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineRenameFieldsProcessorFieldWithDefaults

`func NewObservabilityPipelineRenameFieldsProcessorFieldWithDefaults() *ObservabilityPipelineRenameFieldsProcessorField`

NewObservabilityPipelineRenameFieldsProcessorFieldWithDefaults instantiates a new ObservabilityPipelineRenameFieldsProcessorField object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDestination

`func (o *ObservabilityPipelineRenameFieldsProcessorField) GetDestination() string`

GetDestination returns the Destination field if non-nil, zero value otherwise.

### GetDestinationOk

`func (o *ObservabilityPipelineRenameFieldsProcessorField) GetDestinationOk() (*string, bool)`

GetDestinationOk returns a tuple with the Destination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestination

`func (o *ObservabilityPipelineRenameFieldsProcessorField) SetDestination(v string)`

SetDestination sets Destination field to given value.


### GetPreserveSource

`func (o *ObservabilityPipelineRenameFieldsProcessorField) GetPreserveSource() bool`

GetPreserveSource returns the PreserveSource field if non-nil, zero value otherwise.

### GetPreserveSourceOk

`func (o *ObservabilityPipelineRenameFieldsProcessorField) GetPreserveSourceOk() (*bool, bool)`

GetPreserveSourceOk returns a tuple with the PreserveSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreserveSource

`func (o *ObservabilityPipelineRenameFieldsProcessorField) SetPreserveSource(v bool)`

SetPreserveSource sets PreserveSource field to given value.


### GetSource

`func (o *ObservabilityPipelineRenameFieldsProcessorField) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ObservabilityPipelineRenameFieldsProcessorField) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ObservabilityPipelineRenameFieldsProcessorField) SetSource(v string)`

SetSource sets Source field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


