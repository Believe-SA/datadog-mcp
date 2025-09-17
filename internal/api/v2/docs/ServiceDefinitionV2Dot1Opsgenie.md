# ServiceDefinitionV2Dot1Opsgenie

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Region** | Pointer to [**ServiceDefinitionV2Dot1OpsgenieRegion**](ServiceDefinitionV2Dot1OpsgenieRegion.md) |  | [optional] 
**ServiceUrl** | **string** | Opsgenie service url. | 

## Methods

### NewServiceDefinitionV2Dot1Opsgenie

`func NewServiceDefinitionV2Dot1Opsgenie(serviceUrl string, ) *ServiceDefinitionV2Dot1Opsgenie`

NewServiceDefinitionV2Dot1Opsgenie instantiates a new ServiceDefinitionV2Dot1Opsgenie object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2Dot1OpsgenieWithDefaults

`func NewServiceDefinitionV2Dot1OpsgenieWithDefaults() *ServiceDefinitionV2Dot1Opsgenie`

NewServiceDefinitionV2Dot1OpsgenieWithDefaults instantiates a new ServiceDefinitionV2Dot1Opsgenie object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRegion

`func (o *ServiceDefinitionV2Dot1Opsgenie) GetRegion() ServiceDefinitionV2Dot1OpsgenieRegion`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ServiceDefinitionV2Dot1Opsgenie) GetRegionOk() (*ServiceDefinitionV2Dot1OpsgenieRegion, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ServiceDefinitionV2Dot1Opsgenie) SetRegion(v ServiceDefinitionV2Dot1OpsgenieRegion)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *ServiceDefinitionV2Dot1Opsgenie) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### GetServiceUrl

`func (o *ServiceDefinitionV2Dot1Opsgenie) GetServiceUrl() string`

GetServiceUrl returns the ServiceUrl field if non-nil, zero value otherwise.

### GetServiceUrlOk

`func (o *ServiceDefinitionV2Dot1Opsgenie) GetServiceUrlOk() (*string, bool)`

GetServiceUrlOk returns a tuple with the ServiceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceUrl

`func (o *ServiceDefinitionV2Dot1Opsgenie) SetServiceUrl(v string)`

SetServiceUrl sets ServiceUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


