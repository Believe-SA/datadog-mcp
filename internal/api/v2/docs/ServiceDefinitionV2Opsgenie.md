# ServiceDefinitionV2Opsgenie

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Region** | Pointer to [**ServiceDefinitionV2OpsgenieRegion**](ServiceDefinitionV2OpsgenieRegion.md) |  | [optional] 
**ServiceUrl** | **string** | Opsgenie service url. | 

## Methods

### NewServiceDefinitionV2Opsgenie

`func NewServiceDefinitionV2Opsgenie(serviceUrl string, ) *ServiceDefinitionV2Opsgenie`

NewServiceDefinitionV2Opsgenie instantiates a new ServiceDefinitionV2Opsgenie object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2OpsgenieWithDefaults

`func NewServiceDefinitionV2OpsgenieWithDefaults() *ServiceDefinitionV2Opsgenie`

NewServiceDefinitionV2OpsgenieWithDefaults instantiates a new ServiceDefinitionV2Opsgenie object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRegion

`func (o *ServiceDefinitionV2Opsgenie) GetRegion() ServiceDefinitionV2OpsgenieRegion`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ServiceDefinitionV2Opsgenie) GetRegionOk() (*ServiceDefinitionV2OpsgenieRegion, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ServiceDefinitionV2Opsgenie) SetRegion(v ServiceDefinitionV2OpsgenieRegion)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *ServiceDefinitionV2Opsgenie) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### GetServiceUrl

`func (o *ServiceDefinitionV2Opsgenie) GetServiceUrl() string`

GetServiceUrl returns the ServiceUrl field if non-nil, zero value otherwise.

### GetServiceUrlOk

`func (o *ServiceDefinitionV2Opsgenie) GetServiceUrlOk() (*string, bool)`

GetServiceUrlOk returns a tuple with the ServiceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceUrl

`func (o *ServiceDefinitionV2Opsgenie) SetServiceUrl(v string)`

SetServiceUrl sets ServiceUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


