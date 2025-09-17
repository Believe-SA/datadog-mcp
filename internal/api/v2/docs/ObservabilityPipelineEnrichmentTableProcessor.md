# ObservabilityPipelineEnrichmentTableProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**File** | Pointer to [**ObservabilityPipelineEnrichmentTableFile**](ObservabilityPipelineEnrichmentTableFile.md) |  | [optional] 
**Geoip** | Pointer to [**ObservabilityPipelineEnrichmentTableGeoIp**](ObservabilityPipelineEnrichmentTableGeoIp.md) |  | [optional] 
**Id** | **string** | The unique identifier for this processor. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the input for this processor. | 
**Target** | **string** | Path where enrichment results should be stored in the log. | 
**Type** | [**ObservabilityPipelineEnrichmentTableProcessorType**](ObservabilityPipelineEnrichmentTableProcessorType.md) |  | [default to ENRICHMENT_TABLE]

## Methods

### NewObservabilityPipelineEnrichmentTableProcessor

`func NewObservabilityPipelineEnrichmentTableProcessor(id string, include string, inputs []string, target string, type_ ObservabilityPipelineEnrichmentTableProcessorType, ) *ObservabilityPipelineEnrichmentTableProcessor`

NewObservabilityPipelineEnrichmentTableProcessor instantiates a new ObservabilityPipelineEnrichmentTableProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineEnrichmentTableProcessorWithDefaults

`func NewObservabilityPipelineEnrichmentTableProcessorWithDefaults() *ObservabilityPipelineEnrichmentTableProcessor`

NewObservabilityPipelineEnrichmentTableProcessorWithDefaults instantiates a new ObservabilityPipelineEnrichmentTableProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFile

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetFile() ObservabilityPipelineEnrichmentTableFile`

GetFile returns the File field if non-nil, zero value otherwise.

### GetFileOk

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetFileOk() (*ObservabilityPipelineEnrichmentTableFile, bool)`

GetFileOk returns a tuple with the File field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFile

`func (o *ObservabilityPipelineEnrichmentTableProcessor) SetFile(v ObservabilityPipelineEnrichmentTableFile)`

SetFile sets File field to given value.

### HasFile

`func (o *ObservabilityPipelineEnrichmentTableProcessor) HasFile() bool`

HasFile returns a boolean if a field has been set.

### GetGeoip

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetGeoip() ObservabilityPipelineEnrichmentTableGeoIp`

GetGeoip returns the Geoip field if non-nil, zero value otherwise.

### GetGeoipOk

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetGeoipOk() (*ObservabilityPipelineEnrichmentTableGeoIp, bool)`

GetGeoipOk returns a tuple with the Geoip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeoip

`func (o *ObservabilityPipelineEnrichmentTableProcessor) SetGeoip(v ObservabilityPipelineEnrichmentTableGeoIp)`

SetGeoip sets Geoip field to given value.

### HasGeoip

`func (o *ObservabilityPipelineEnrichmentTableProcessor) HasGeoip() bool`

HasGeoip returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineEnrichmentTableProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineEnrichmentTableProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineEnrichmentTableProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetTarget

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *ObservabilityPipelineEnrichmentTableProcessor) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetType

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetType() ObservabilityPipelineEnrichmentTableProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineEnrichmentTableProcessor) GetTypeOk() (*ObservabilityPipelineEnrichmentTableProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineEnrichmentTableProcessor) SetType(v ObservabilityPipelineEnrichmentTableProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


