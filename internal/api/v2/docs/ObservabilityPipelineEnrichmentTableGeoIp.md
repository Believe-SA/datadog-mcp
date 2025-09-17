# ObservabilityPipelineEnrichmentTableGeoIp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**KeyField** | **string** | Path to the IP field in the log. | 
**Locale** | **string** | Locale used to resolve geographical names. | 
**Path** | **string** | Path to the GeoIP database file. | 

## Methods

### NewObservabilityPipelineEnrichmentTableGeoIp

`func NewObservabilityPipelineEnrichmentTableGeoIp(keyField string, locale string, path string, ) *ObservabilityPipelineEnrichmentTableGeoIp`

NewObservabilityPipelineEnrichmentTableGeoIp instantiates a new ObservabilityPipelineEnrichmentTableGeoIp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineEnrichmentTableGeoIpWithDefaults

`func NewObservabilityPipelineEnrichmentTableGeoIpWithDefaults() *ObservabilityPipelineEnrichmentTableGeoIp`

NewObservabilityPipelineEnrichmentTableGeoIpWithDefaults instantiates a new ObservabilityPipelineEnrichmentTableGeoIp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKeyField

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) GetKeyField() string`

GetKeyField returns the KeyField field if non-nil, zero value otherwise.

### GetKeyFieldOk

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) GetKeyFieldOk() (*string, bool)`

GetKeyFieldOk returns a tuple with the KeyField field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyField

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) SetKeyField(v string)`

SetKeyField sets KeyField field to given value.


### GetLocale

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) SetLocale(v string)`

SetLocale sets Locale field to given value.


### GetPath

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ObservabilityPipelineEnrichmentTableGeoIp) SetPath(v string)`

SetPath sets Path field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


