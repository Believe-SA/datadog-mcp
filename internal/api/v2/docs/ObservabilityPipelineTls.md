# ObservabilityPipelineTls

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CaFile** | Pointer to **string** | Path to the Certificate Authority (CA) file used to validate the server’s TLS certificate. | [optional] 
**CrtFile** | **string** | Path to the TLS client certificate file used to authenticate the pipeline component with upstream or downstream services. | 
**KeyFile** | Pointer to **string** | Path to the private key file associated with the TLS client certificate. Used for mutual TLS authentication. | [optional] 

## Methods

### NewObservabilityPipelineTls

`func NewObservabilityPipelineTls(crtFile string, ) *ObservabilityPipelineTls`

NewObservabilityPipelineTls instantiates a new ObservabilityPipelineTls object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineTlsWithDefaults

`func NewObservabilityPipelineTlsWithDefaults() *ObservabilityPipelineTls`

NewObservabilityPipelineTlsWithDefaults instantiates a new ObservabilityPipelineTls object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCaFile

`func (o *ObservabilityPipelineTls) GetCaFile() string`

GetCaFile returns the CaFile field if non-nil, zero value otherwise.

### GetCaFileOk

`func (o *ObservabilityPipelineTls) GetCaFileOk() (*string, bool)`

GetCaFileOk returns a tuple with the CaFile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaFile

`func (o *ObservabilityPipelineTls) SetCaFile(v string)`

SetCaFile sets CaFile field to given value.

### HasCaFile

`func (o *ObservabilityPipelineTls) HasCaFile() bool`

HasCaFile returns a boolean if a field has been set.

### GetCrtFile

`func (o *ObservabilityPipelineTls) GetCrtFile() string`

GetCrtFile returns the CrtFile field if non-nil, zero value otherwise.

### GetCrtFileOk

`func (o *ObservabilityPipelineTls) GetCrtFileOk() (*string, bool)`

GetCrtFileOk returns a tuple with the CrtFile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrtFile

`func (o *ObservabilityPipelineTls) SetCrtFile(v string)`

SetCrtFile sets CrtFile field to given value.


### GetKeyFile

`func (o *ObservabilityPipelineTls) GetKeyFile() string`

GetKeyFile returns the KeyFile field if non-nil, zero value otherwise.

### GetKeyFileOk

`func (o *ObservabilityPipelineTls) GetKeyFileOk() (*string, bool)`

GetKeyFileOk returns a tuple with the KeyFile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyFile

`func (o *ObservabilityPipelineTls) SetKeyFile(v string)`

SetKeyFile sets KeyFile field to given value.

### HasKeyFile

`func (o *ObservabilityPipelineTls) HasKeyFile() bool`

HasKeyFile returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


