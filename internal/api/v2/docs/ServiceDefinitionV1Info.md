# ServiceDefinitionV1Info

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DdService** | **string** | Unique identifier of the service. Must be unique across all services and is used to match with a service in Datadog. | 
**Description** | Pointer to **string** | A short description of the service. | [optional] 
**DisplayName** | Pointer to **string** | A friendly name of the service. | [optional] 
**ServiceTier** | Pointer to **string** | Service tier. | [optional] 

## Methods

### NewServiceDefinitionV1Info

`func NewServiceDefinitionV1Info(ddService string, ) *ServiceDefinitionV1Info`

NewServiceDefinitionV1Info instantiates a new ServiceDefinitionV1Info object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV1InfoWithDefaults

`func NewServiceDefinitionV1InfoWithDefaults() *ServiceDefinitionV1Info`

NewServiceDefinitionV1InfoWithDefaults instantiates a new ServiceDefinitionV1Info object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDdService

`func (o *ServiceDefinitionV1Info) GetDdService() string`

GetDdService returns the DdService field if non-nil, zero value otherwise.

### GetDdServiceOk

`func (o *ServiceDefinitionV1Info) GetDdServiceOk() (*string, bool)`

GetDdServiceOk returns a tuple with the DdService field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdService

`func (o *ServiceDefinitionV1Info) SetDdService(v string)`

SetDdService sets DdService field to given value.


### GetDescription

`func (o *ServiceDefinitionV1Info) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ServiceDefinitionV1Info) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ServiceDefinitionV1Info) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ServiceDefinitionV1Info) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *ServiceDefinitionV1Info) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ServiceDefinitionV1Info) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ServiceDefinitionV1Info) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ServiceDefinitionV1Info) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetServiceTier

`func (o *ServiceDefinitionV1Info) GetServiceTier() string`

GetServiceTier returns the ServiceTier field if non-nil, zero value otherwise.

### GetServiceTierOk

`func (o *ServiceDefinitionV1Info) GetServiceTierOk() (*string, bool)`

GetServiceTierOk returns a tuple with the ServiceTier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceTier

`func (o *ServiceDefinitionV1Info) SetServiceTier(v string)`

SetServiceTier sets ServiceTier field to given value.

### HasServiceTier

`func (o *ServiceDefinitionV1Info) HasServiceTier() bool`

HasServiceTier returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


