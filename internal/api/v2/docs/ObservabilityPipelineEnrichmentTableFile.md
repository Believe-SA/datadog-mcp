# ObservabilityPipelineEnrichmentTableFile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Encoding** | [**ObservabilityPipelineEnrichmentTableFileEncoding**](ObservabilityPipelineEnrichmentTableFileEncoding.md) |  | 
**Key** | [**[]ObservabilityPipelineEnrichmentTableFileKeyItems**](ObservabilityPipelineEnrichmentTableFileKeyItems.md) | Key fields used to look up enrichment values. | 
**Path** | **string** | Path to the CSV file. | 
**Schema** | [**[]ObservabilityPipelineEnrichmentTableFileSchemaItems**](ObservabilityPipelineEnrichmentTableFileSchemaItems.md) | Schema defining column names and their types. | 

## Methods

### NewObservabilityPipelineEnrichmentTableFile

`func NewObservabilityPipelineEnrichmentTableFile(encoding ObservabilityPipelineEnrichmentTableFileEncoding, key []ObservabilityPipelineEnrichmentTableFileKeyItems, path string, schema []ObservabilityPipelineEnrichmentTableFileSchemaItems, ) *ObservabilityPipelineEnrichmentTableFile`

NewObservabilityPipelineEnrichmentTableFile instantiates a new ObservabilityPipelineEnrichmentTableFile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineEnrichmentTableFileWithDefaults

`func NewObservabilityPipelineEnrichmentTableFileWithDefaults() *ObservabilityPipelineEnrichmentTableFile`

NewObservabilityPipelineEnrichmentTableFileWithDefaults instantiates a new ObservabilityPipelineEnrichmentTableFile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEncoding

`func (o *ObservabilityPipelineEnrichmentTableFile) GetEncoding() ObservabilityPipelineEnrichmentTableFileEncoding`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *ObservabilityPipelineEnrichmentTableFile) GetEncodingOk() (*ObservabilityPipelineEnrichmentTableFileEncoding, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *ObservabilityPipelineEnrichmentTableFile) SetEncoding(v ObservabilityPipelineEnrichmentTableFileEncoding)`

SetEncoding sets Encoding field to given value.


### GetKey

`func (o *ObservabilityPipelineEnrichmentTableFile) GetKey() []ObservabilityPipelineEnrichmentTableFileKeyItems`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ObservabilityPipelineEnrichmentTableFile) GetKeyOk() (*[]ObservabilityPipelineEnrichmentTableFileKeyItems, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ObservabilityPipelineEnrichmentTableFile) SetKey(v []ObservabilityPipelineEnrichmentTableFileKeyItems)`

SetKey sets Key field to given value.


### GetPath

`func (o *ObservabilityPipelineEnrichmentTableFile) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ObservabilityPipelineEnrichmentTableFile) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ObservabilityPipelineEnrichmentTableFile) SetPath(v string)`

SetPath sets Path field to given value.


### GetSchema

`func (o *ObservabilityPipelineEnrichmentTableFile) GetSchema() []ObservabilityPipelineEnrichmentTableFileSchemaItems`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *ObservabilityPipelineEnrichmentTableFile) GetSchemaOk() (*[]ObservabilityPipelineEnrichmentTableFileSchemaItems, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *ObservabilityPipelineEnrichmentTableFile) SetSchema(v []ObservabilityPipelineEnrichmentTableFileSchemaItems)`

SetSchema sets Schema field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


